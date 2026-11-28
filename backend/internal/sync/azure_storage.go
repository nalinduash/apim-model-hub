/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package sync

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azdatalake"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azdatalake/directory"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azdatalake/filesystem"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azdatalake/service"
	"github.com/wso2/policyhub/internal/config"
	"github.com/wso2/policyhub/internal/errs"
	"github.com/wso2/policyhub/internal/logging"
	"github.com/wso2/policyhub/internal/url"
	"go.uber.org/zap"
)

// readSeekCloser wraps a bytes.Reader to implement io.ReadSeekCloser for ADLS Gen2 compatibility
type readSeekCloser struct {
	*bytes.Reader
}

func (r *readSeekCloser) Close() error {
	return nil // bytes.Reader doesn't need closing
}

func newReadSeekCloser(data []byte) io.ReadSeekCloser {
	return &readSeekCloser{bytes.NewReader(data)}
}

// fileInfo holds information about a file to be uploaded
type fileInfo struct {
	localPath  string
	remotePath string
	content    []byte
	size       int64
}

// AzureStorage handles Azure ADLS Gen2 operations with native hierarchical namespace support
// This implementation prioritizes ADLS Gen2 atomic operations for maximum efficiency
type AzureStorage struct {
	dlsClient  *service.Client // ADLS Gen2 client for all operations
	filesystem string          // ADLS Gen2 filesystem name
	basePath   string
	logger     *logging.Logger
	urlService *url.Service
	cfg        *config.Config
}

// NewAzureStorage creates a new ADLS Gen2 optimized storage client
func NewAzureStorage(cfg *config.Config, logger *logging.Logger) (*AzureStorage, error) {
	var dlsClient *service.Client
	var err error

	// Create URL service
	urlService := url.NewService(&cfg.Storage)

	if cfg.Storage.AccountKey != "" {
		// Use shared key authentication for ADLS Gen2
		dlsServiceURL := fmt.Sprintf("https://%s.dfs.core.windows.net/", cfg.Storage.AccountName)
		dlsCred, dlsCredErr := azdatalake.NewSharedKeyCredential(cfg.Storage.AccountName, cfg.Storage.AccountKey)
		if dlsCredErr != nil {
			return nil, errs.NewInternalError("failed to create ADLS Gen2 credential", map[string]any{"error": dlsCredErr.Error()})
		}
		dlsClient, err = service.NewClientWithSharedKeyCredential(dlsServiceURL, dlsCred, nil)
		if err != nil {
			return nil, errs.NewInternalError("failed to create ADLS Gen2 client", map[string]any{"error": err.Error()})
		}
	} else {
		// Use managed identity for ADLS Gen2
		cred, credErr := azidentity.NewDefaultAzureCredential(nil)
		if credErr != nil {
			return nil, errs.NewInternalError("failed to create default Azure credential", map[string]any{"error": credErr.Error()})
		}

		dlsServiceURL := fmt.Sprintf("https://%s.dfs.core.windows.net/", cfg.Storage.AccountName)
		dlsClient, err = service.NewClient(dlsServiceURL, cred, nil)
		if err != nil {
			return nil, errs.NewInternalError("failed to create ADLS Gen2 client", map[string]any{"error": err.Error()})
		}
	}

	// Test basic connectivity by checking if filesystem exists
	azureStorage := &AzureStorage{
		dlsClient:  dlsClient,
		filesystem: cfg.Storage.ContainerName,
		basePath:   cfg.Storage.BasePath,
		logger:     logger,
		urlService: urlService,
		cfg:        cfg,
	}

	if connectErr := azureStorage.testConnectivity(); connectErr != nil {
		logger.Warn("Azure Storage connectivity test failed", zap.Error(connectErr))
	}

	return azureStorage, nil
}

// UploadArtifact uploads a policy artifact to Azure Blob Storage

// UploadDirectory uploads an entire directory structure using optimized ADLS Gen2 operations
// This method ensures atomic directory creation and efficient file uploads
func (a *AzureStorage) UploadDirectory(ctx context.Context, localPath, remotePath string) *errs.AppError {
	a.logger.Info("Uploading directory using optimized ADLS Gen2 operations",
		zap.String("local_path", localPath),
		zap.String("remote_path", remotePath))

	// Get filesystem client for ADLS Gen2
	filesystemClient := a.dlsClient.NewFileSystemClient(a.filesystem)

	// Normalize remote path - remove trailing slashes
	normalizedRemotePath := strings.TrimSuffix(remotePath, "/")

	// Collect all files and directories in a single pass
	var files []fileInfo
	dirSet := make(map[string]bool)

	// Walk directory and collect file information
	err := filepath.Walk(localPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return fmt.Errorf("walk error for path %s: %w", path, err)
		}

		if info.IsDir() {
			return nil
		}

		// Skip hidden files and non-regular files
		if strings.HasPrefix(info.Name(), ".") || !info.Mode().IsRegular() {
			return nil
		}

		// Get relative path from local directory
		relPath, err := filepath.Rel(localPath, path)
		if err != nil {
			return fmt.Errorf("failed to get relative path for %s: %w", path, err)
		}

		// Build ADLS Gen2 file path (normalize to forward slashes)
		remoteFilePath := normalizedRemotePath + "/" + filepath.ToSlash(relPath)

		// Read file content
		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", path, err)
		}

		files = append(files, fileInfo{
			localPath:  path,
			remotePath: remoteFilePath,
			content:    content,
			size:       info.Size(),
		})

		// Track parent directories that need creation
		a.collectParentDirs(remoteFilePath, normalizedRemotePath, dirSet)

		return nil
	})

	if err != nil {
		return errs.NewInternalError("failed to walk directory", map[string]any{"error": err.Error()})
	}

	// Convert directory set to sorted slice (shallowest first)
	dirsToCreate := a.sortDirectories(dirSet)

	// Create all required directories first
	if err := a.createDirectoriesBatch(ctx, filesystemClient, dirsToCreate); err != nil {
		return err
	}

	// Upload all files using optimized batch approach
	if err := a.uploadFilesBatch(ctx, filesystemClient, files); err != nil {
		return err
	}

	a.logger.Info("Successfully uploaded directory to ADLS Gen2",
		zap.String("local_path", localPath),
		zap.String("remote_path", remotePath),
		zap.Int("file_count", len(files)),
		zap.Int("dir_count", len(dirsToCreate)))

	return nil
}

// collectParentDirs collects all parent directories that need to be created for a file path
func (a *AzureStorage) collectParentDirs(filePath, basePath string, dirSet map[string]bool) {
	currentPath := filepath.Dir(filePath)
	for currentPath != "." && currentPath != "/" && currentPath != "" && currentPath != basePath {
		if currentPath == filepath.Dir(currentPath) {
			break // Avoid infinite loop
		}
		dirSet[currentPath] = true
		currentPath = filepath.Dir(currentPath)
	}
}

// sortDirectories sorts directories by depth (shallowest first) for optimal creation order
func (a *AzureStorage) sortDirectories(dirSet map[string]bool) []string {
	dirs := make([]string, 0, len(dirSet))
	for dir := range dirSet {
		dirs = append(dirs, dir)
	}

	sort.Slice(dirs, func(i, j int) bool {
		return strings.Count(dirs[i], "/") < strings.Count(dirs[j], "/")
	})

	return dirs
}

// createDirectoriesBatch creates all required directories in optimal order
func (a *AzureStorage) createDirectoriesBatch(ctx context.Context, filesystemClient *filesystem.Client, dirs []string) *errs.AppError {
	if len(dirs) == 0 {
		return nil
	}

	for _, dirPath := range dirs {
		// Check context before each operation
		if ctx.Err() != nil {
			return errs.NewInternalError("context canceled before directory creation", map[string]any{
				"directory": dirPath,
				"error":     ctx.Err().Error(),
			})
		}

		dirClient := filesystemClient.NewDirectoryClient(dirPath)
		_, err := dirClient.Create(ctx, nil)
		if err != nil {
			var respErr *azcore.ResponseError
			if errors.As(err, &respErr) && respErr.StatusCode == 409 {
				continue // Directory already exists, not an error
			}

			return errs.NewInternalError("failed to create directory", map[string]any{
				"directory": dirPath,
				"error":     err.Error(),
			})
		}
	}

	return nil
}

// uploadFilesBatch uploads all files using the optimized ADLS Gen2 Create+AppendData+FlushData pattern
func (a *AzureStorage) uploadFilesBatch(ctx context.Context, filesystemClient *filesystem.Client, files []fileInfo) *errs.AppError {
	if len(files) == 0 {
		return nil
	}

	for _, file := range files {
		if err := a.uploadSingleFileADLS(ctx, filesystemClient, file); err != nil {
			return err
		}

		a.logger.Debug("Uploaded file to ADLS Gen2",
			zap.String("local_file", file.localPath),
			zap.String("remote_file", file.remotePath),
			zap.Int64("size", file.size))
	}

	return nil
}

// uploadSingleFileADLS uploads a single file using the proper ADLS Gen2 Create+AppendData+FlushData pattern
func (a *AzureStorage) uploadSingleFileADLS(ctx context.Context, filesystemClient *filesystem.Client, file fileInfo) *errs.AppError {
	fileClient := filesystemClient.NewFileClient(file.remotePath)

	// Step 1: Create empty file
	_, err := fileClient.Create(ctx, nil)
	if err != nil {
		return errs.NewInternalError("failed to create file in ADLS Gen2", map[string]any{
			"remote_path": file.remotePath,
			"error":       err.Error(),
		})
	}

	// Step 2: Append data (only if file has content)
	if len(file.content) > 0 {
		_, err = fileClient.AppendData(ctx, 0, newReadSeekCloser(file.content), nil)
		if err != nil {
			return errs.NewInternalError("failed to append data to ADLS Gen2 file", map[string]any{
				"remote_path": file.remotePath,
				"error":       err.Error(),
			})
		}
	}

	// Step 3: Flush data to finalize the file
	flushPos := int64(len(file.content))
	_, err = fileClient.FlushData(ctx, flushPos, nil)
	if err != nil {
		return errs.NewInternalError("failed to flush ADLS Gen2 file", map[string]any{
			"remote_path": file.remotePath,
			"error":       err.Error(),
		})
	}

	return nil
}

// MoveDirectory performs atomic directory rename using ADLS Gen2 native operations
// This ensures all parent directories exist before the rename operation
func (a *AzureStorage) MoveDirectory(ctx context.Context, sourcePath, destPath string) *errs.AppError {
	a.logger.Info("Moving directory using ADLS Gen2 atomic rename operation",
		zap.String("source_path", sourcePath),
		zap.String("dest_path", destPath))

	filesystemClient := a.dlsClient.NewFileSystemClient(a.filesystem)

	// Normalize paths - remove trailing slashes for ADLS Gen2 compatibility
	sourcePath = a.normalizePath(sourcePath)
	destPath = a.normalizePath(destPath)

	// Verify source directory exists
	if err := a.ensureDirectoryExists(ctx, filesystemClient, sourcePath); err != nil {
		return err
	}

	// Ensure all parent directories for destination exist
	if err := a.ensureParentDirectories(ctx, filesystemClient, destPath); err != nil {
		return err
	}

	// Perform atomic rename operation
	return a.performAtomicRename(ctx, filesystemClient, sourcePath, destPath)
}

// normalizePath removes trailing slashes and normalizes path for ADLS Gen2
func (a *AzureStorage) normalizePath(path string) string {
	return strings.TrimSuffix(path, "/")
}

// ensureDirectoryExists verifies that a directory exists and is accessible
func (a *AzureStorage) ensureDirectoryExists(ctx context.Context, filesystemClient *filesystem.Client, dirPath string) *errs.AppError {
	dirClient := filesystemClient.NewDirectoryClient(dirPath)

	_, err := dirClient.GetProperties(ctx, nil)
	if err != nil {
		return errs.NewInternalError("source directory not found or inaccessible", map[string]any{
			"source_path": dirPath,
			"error":       err.Error(),
		})
	}

	return nil
}

// ensureParentDirectories creates all parent directories required for the destination path
func (a *AzureStorage) ensureParentDirectories(ctx context.Context, filesystemClient *filesystem.Client, destPath string) *errs.AppError {
	parentDirs := a.getParentDirectories(destPath)

	if len(parentDirs) == 0 {
		return nil
	}

	for _, parentDir := range parentDirs {
		dirClient := filesystemClient.NewDirectoryClient(parentDir)
		_, err := dirClient.Create(ctx, nil)
		if err != nil {
			var respErr *azcore.ResponseError
			if errors.As(err, &respErr) && respErr.StatusCode == 409 {
				continue // Directory already exists, not an error
			}
			return errs.NewInternalError("failed to create parent directory", map[string]any{
				"directory": parentDir,
				"error":     err.Error(),
			})
		}
	}

	return nil
}

// getParentDirectories returns all parent directories that need to be created, in correct order
func (a *AzureStorage) getParentDirectories(destPath string) []string {
	var parentDirs []string
	currentPath := filepath.Dir(destPath)

	// Walk up the directory tree, collecting parent directories
	for currentPath != "." && currentPath != "/" && currentPath != "" {
		if currentPath == filepath.Dir(currentPath) {
			break // Avoid infinite loop at root
		}

		// Skip invalid paths that could cause issues
		if currentPath == "." || currentPath == "/" {
			break
		}

		parentDirs = append([]string{currentPath}, parentDirs...) // Prepend for correct order
		currentPath = filepath.Dir(currentPath)
	}

	return parentDirs
}

// performAtomicRename executes the atomic directory rename operation
func (a *AzureStorage) performAtomicRename(ctx context.Context, filesystemClient *filesystem.Client, sourcePath, destPath string) *errs.AppError {
	dirClient := filesystemClient.NewDirectoryClient(sourcePath)

	_, err := dirClient.Rename(ctx, destPath, nil)
	if err != nil {
		return errs.NewInternalError("failed to rename directory atomically", map[string]any{
			"source_path": sourcePath,
			"dest_path":   destPath,
			"error":       err.Error(),
		})
	}

	a.logger.Info("Successfully moved directory using ADLS Gen2 atomic rename",
		zap.String("source_path", sourcePath),
		zap.String("dest_path", destPath))

	return nil
}

// DeleteDirectoryRecursive deletes an entire directory tree using ADLS Gen2 atomic operation
// This uses the hierarchical namespace capability for true recursive directory deletion
func (a *AzureStorage) DeleteDirectoryRecursive(ctx context.Context, path string) error {
	a.logger.Info("Recursively deleting directory using ADLS Gen2 atomic operation",
		zap.String("path", path))

	filesystemClient := a.dlsClient.NewFileSystemClient(a.filesystem)

	// Normalize path for ADLS Gen2 compatibility
	normalizedPath := a.normalizePath(path)

	// Verify directory exists before attempting deletion
	if err := a.ensureDirectoryExists(ctx, filesystemClient, normalizedPath); err != nil {
		// If directory doesn't exist, consider it successfully deleted
		var appErr *errs.AppError
		if errors.As(err, &appErr) {
			a.logger.Debug("Directory does not exist - deletion considered successful",
				zap.String("path", normalizedPath))
			return nil
		}
		return fmt.Errorf("failed to verify directory existence: %w", err)
	}

	// Perform atomic recursive delete
	return a.performAtomicDelete(ctx, filesystemClient, normalizedPath)
}

// performAtomicDelete executes the atomic recursive directory deletion
func (a *AzureStorage) performAtomicDelete(ctx context.Context, filesystemClient *filesystem.Client, path string) error {
	dirClient := filesystemClient.NewDirectoryClient(path)

	_, err := dirClient.Delete(ctx, &directory.DeleteOptions{})
	if err != nil {
		var respErr *azcore.ResponseError
		if errors.As(err, &respErr) && respErr.StatusCode == 404 {
			a.logger.Debug("Directory already deleted", zap.String("path", path))
			return nil // Already deleted, not an error
		}
		return fmt.Errorf("failed to delete directory atomically: %w", err)
	}

	a.logger.Info("Successfully deleted directory using ADLS Gen2 atomic operation",
		zap.String("path", path))

	return nil
}

// CleanupTempDirectory removes an entire temporary directory using optimized recursive delete
func (a *AzureStorage) CleanupTempDirectory(ctx context.Context, tempPrefix string) {
	a.logger.Info("Cleaning up temporary directory",
		zap.String("temp_prefix", tempPrefix))

	if err := a.DeleteDirectoryRecursive(ctx, tempPrefix); err != nil {
		a.logger.Error("Failed to cleanup temporary directory",
			zap.String("temp_prefix", tempPrefix),
			zap.Error(err))
	} else {
		a.logger.Info("Successfully cleaned up temporary directory",
			zap.String("temp_prefix", tempPrefix))
	}
}

// PathExists checks if a path (file or directory) exists in ADLS Gen2
func (a *AzureStorage) PathExists(ctx context.Context, path string) (bool, error) {
	filesystemClient := a.dlsClient.NewFileSystemClient(a.filesystem)
	normalizedPath := a.normalizePath(path)

	// First try as directory
	dirClient := filesystemClient.NewDirectoryClient(normalizedPath)
	_, dirErr := dirClient.GetProperties(ctx, nil)
	if dirErr == nil {
		return true, nil
	}

	// If directory check fails, try as file
	fileClient := filesystemClient.NewFileClient(normalizedPath)
	_, fileErr := fileClient.GetProperties(ctx, nil)
	if fileErr == nil {
		return true, nil
	}

	// Check if both failed with 404 (not found)
	var dirRespErr, fileRespErr *azcore.ResponseError
	dirNotFound := errors.As(dirErr, &dirRespErr) && dirRespErr.StatusCode == 404
	fileNotFound := errors.As(fileErr, &fileRespErr) && fileRespErr.StatusCode == 404

	if dirNotFound && fileNotFound {
		return false, nil
	}

	// Some other error occurred
	return false, fmt.Errorf("failed to check path existence: dirErr=%v, fileErr=%v", dirErr, fileErr)
}

// PromoteBlobs promotes (moves) blobs from temp location to permanent location
// Uses optimized directory move operation for better performance and atomicity
func (a *AzureStorage) PromoteBlobs(ctx context.Context, tempPrefix, finalPrefix string) *errs.AppError {
	a.logger.Info("Promoting blobs using optimized directory move",
		zap.String("temp_prefix", tempPrefix),
		zap.String("final_prefix", finalPrefix))

	// Use optimized directory move instead of individual file copies
	// This is much faster and more atomic
	err := a.MoveDirectory(ctx, tempPrefix, finalPrefix)
	if err != nil {
		a.logger.Error("Failed to promote blobs", zap.Error(err))
	}
	return err
}

// PathPrefixExists checks if any paths exist with the given prefix in ADLS Gen2
func (a *AzureStorage) PathPrefixExists(ctx context.Context, prefix string) (bool, error) {
	filesystemClient := a.dlsClient.NewFileSystemClient(a.filesystem)
	normalizedPrefix := a.normalizePath(prefix)

	// Use filesystem list to check for paths with the prefix
	pager := filesystemClient.NewListPathsPager(false, &filesystem.ListPathsOptions{
		Prefix: &normalizedPrefix,
	})

	// Try to get first page
	if pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			// Check if it's an Azure ResponseError for more details
			if respErr, ok := err.(*azcore.ResponseError); ok {
				// Handle 404 as "no paths found" rather than an error
				// This is expected when checking for orphaned blobs that don't exist
				if respErr.StatusCode == 404 && respErr.ErrorCode == "PathNotFound" {
					return false, nil
				}
			}

			return false, fmt.Errorf("failed to list paths with prefix %s: %w", normalizedPrefix, err)
		}
		exists := len(page.Paths) > 0
		return exists, nil
	}

	return false, nil
}

// ListDocVersions lists all document version directories at the given base path
func (a *AzureStorage) ListDocVersions(ctx context.Context, basePath string) ([]string, error) {
	filesystemClient := a.dlsClient.NewFileSystemClient(a.filesystem)
	normalizedBasePath := a.normalizePath(basePath)

	pager := filesystemClient.NewListPathsPager(false, &filesystem.ListPathsOptions{
		Prefix: &normalizedBasePath,
	})

	versionMap := make(map[string]bool)
	pathCount := 0

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list paths: %w", err)
		}

		for _, pathItem := range page.Paths {
			pathCount++
			if pathItem.Name == nil {
				continue
			}

			pathName := *pathItem.Name
			if len(pathName) <= len(normalizedBasePath)+1 {
				continue
			}

			// Extract relative path from base
			relativePath := pathName[len(normalizedBasePath)+1:]

			// Find the first directory segment which should be the version (e.g., "v1")
			var version string
			if idx := strings.Index(relativePath, "/"); idx > 0 {
				// Case 1: relativePath is "v1/some-file" -> extract "v1"
				version = relativePath[:idx]
			} else if len(relativePath) > 0 && relativePath[0] == 'v' {
				// Case 2: relativePath is just "v1" (the directory itself)
				version = relativePath
			}

			if len(version) > 0 && version[0] == 'v' {
				versionMap[version] = true
			}
		}
	}

	// Convert map keys to slice
	versions := make([]string, 0, len(versionMap))
	for version := range versionMap {
		versions = append(versions, version)
	}

	return versions, nil
}

// ValidatePromotionComplete checks that all required files exist after promotion
func (a *AzureStorage) ValidatePromotionComplete(ctx context.Context, prefix string, requiredFiles []string) error {
	for _, file := range requiredFiles {
		// Ensure proper path joining without double slashes
		cleanPrefix := strings.TrimSuffix(prefix, "/")
		filePath := a.normalizePath(cleanPrefix + "/" + file)

		exists, err := a.PathExists(ctx, filePath)
		if err != nil {
			return fmt.Errorf("failed to check if %s exists: %w", file, err)
		}

		if !exists {
			return fmt.Errorf("required file %s is missing after promotion", file)
		}
	}

	return nil
}

// testConnectivity performs a simple connectivity test to Azure Storage
func (a *AzureStorage) testConnectivity() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filesystemClient := a.dlsClient.NewFileSystemClient(a.filesystem)

	// Try to get filesystem properties
	_, err := filesystemClient.GetProperties(ctx, nil)
	return err
}
