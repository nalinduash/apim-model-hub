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
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/wso2/modelhub/internal/constants"
	"github.com/wso2/modelhub/internal/errs"
	"github.com/wso2/modelhub/internal/logging"
	"github.com/wso2/modelhub/internal/provider"
	"github.com/wso2/modelhub/internal/validation"
)

// Update type constants
const (
	UpdateTypeNoChange     = "NO_CHANGE"
	UpdateTypeMetadataOnly = "METADATA_ONLY_UPDATE"
	UpdateTypeFullUpdate   = "FULL_UPDATE"
)

// Service handles synchronization operations for providers and documentation
type Service struct {
	logger          *logging.Logger
	storage         *AzureStorage
	providerService *provider.Service
}

// NewService creates a new instance of the sync service
func NewService(logger *logging.Logger, storage *AzureStorage, providerService *provider.Service) *Service {
	return &Service{
		logger:          logger,
		storage:         storage,
		providerService: providerService,
	}
}


// CreateProvider publishes a provider minor version with documentation
// Implements the authoritative flow from the Model Hub specification
func (s *Service) CreateProvider(ctx context.Context, req *ProviderCreationRequest) (*SyncResult, error) {
	s.logger.Info("Publishing provider minor version",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID),
		zap.String("provider", req.Metadata.Provider),
		zap.Int64("docs_size", req.DocsZip.Size))

	// Validate request (excluding categories, validated below)
	if err := req.Validate(); err != nil {
		s.logger.Error("Request validation failed",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Error(err))
		return nil, err
	}

	// Step 1: Compute checksums immediately upon request receipt
	docsChecksum, metadataChecksum, err := s.computeChecksums(req)
	if err != nil {
		s.logger.Error("Checksum computation failed",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Error(err))
		return nil, err
	}

	s.logger.Info("Checksums computed",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID),
		zap.String("docs_checksum", docsChecksum),
		zap.String("metadata_checksum", metadataChecksum))

	existingVersion, svcErr := s.providerService.GetProviderVersion(ctx, req.ProviderName, req.Version)
	if svcErr != nil {
		// Check if it's a not found error
		if appErr, ok := svcErr.(*errs.AppError); ok && appErr.HTTPStatus == constants.HTTPStatusNotFound {
			existingVersion = nil
			s.logger.Info("No existing version found",
				zap.String("provider_name", req.ProviderName),
				zap.String("version", req.Version),
				zap.String("request_id", req.RequestID))
		} else {
			s.logger.Error("Failed to check existing version",
				zap.String("provider_name", req.ProviderName),
				zap.String("version", req.Version),
				zap.String("request_id", req.RequestID),
				zap.Error(svcErr))
			return nil, errs.NewInternalError("failed to check existing version", map[string]any{"error": svcErr.Error()})
		}
	} else {
		s.logger.Info("Existing version found",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Int32("existing_doc_version", existingVersion.DocVersion))
	}

	// Step 2: Determine update type and handle fast exit cases
	updateType := s.determineUpdateType(existingVersion, docsChecksum, metadataChecksum)
	s.logger.Info("Update type determined",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID),
		zap.String("update_type", updateType))

	switch updateType {
	case UpdateTypeNoChange:
		return s.updateNoChange(req, existingVersion)
	case UpdateTypeMetadataOnly:
		return s.updateMetadataOnly(ctx, req, existingVersion, metadataChecksum)
	case UpdateTypeFullUpdate:
		return s.createFullUpdate(ctx, req, docsChecksum, metadataChecksum)
	default:
		s.logger.Error("Unknown update type",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.String("update_type", updateType))
		return nil, errs.NewInternalError("unknown update type", map[string]any{"update_type": updateType})
	}
}

// updateNoChange handles the no change case
func (s *Service) updateNoChange(req *ProviderCreationRequest, existingVersion *provider.ProviderVersion) (*SyncResult, error) {
	s.logger.Info("No changes detected, scheduling cleanup",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID))

	// Schedule cleanup even on NO_CHANGE to clean up orphaned versions
	if cleanupQueue := GetCleanupQueue(); cleanupQueue != nil && existingVersion != nil {
		cleanupQueue.Schedule(CleanupTask{
			ProviderName:        req.ProviderName,
			Version:             req.Version,
			CommittedDocVersion: existingVersion.DocVersion,
			GracePeriod:         constants.CleanupGracePeriod,
		})
	}

	return &SyncResult{
		ProviderName: req.ProviderName,
		Version:      req.Version,
		Status:       "no_change",
	}, nil
}

// computeChecksums computes SHA256 checksums for docs.zip and metadata.json
func (s *Service) computeChecksums(req *ProviderCreationRequest) (string, string, *errs.AppError) {
	// Compute docs checksum
	docsHash := sha256.Sum256([]byte(req.DocsZip.Content))
	docsChecksum := hex.EncodeToString(docsHash[:])

	// Compute metadata checksum
	metadataBytes, err := json.Marshal(req.Metadata)
	if err != nil {
		return "", "", errs.NewInternalError("failed to marshal metadata", map[string]any{"error": err.Error()})
	}
	metadataHash := sha256.Sum256(metadataBytes)
	metadataChecksum := hex.EncodeToString(metadataHash[:])

	return docsChecksum, metadataChecksum, nil
}

// determineUpdateType determines the type of update based on checksums
func (s *Service) determineUpdateType(existingVersion *provider.ProviderVersion, docsChecksum, metadataChecksum string) string {
	if existingVersion == nil {
		return UpdateTypeFullUpdate
	}

	existingDocsChecksum := ""
	existingMetadataChecksum := ""
	if existingVersion.DocsChecksum != nil {
		existingDocsChecksum = *existingVersion.DocsChecksum
	}
	if existingVersion.MetadataChecksum != nil {
		existingMetadataChecksum = *existingVersion.MetadataChecksum
	}

	docsSame := existingDocsChecksum == docsChecksum
	metadataSame := existingMetadataChecksum == metadataChecksum

	switch {
	case docsSame && metadataSame:
		return UpdateTypeNoChange
	case docsSame && !metadataSame:
		return UpdateTypeMetadataOnly
	default:
		return UpdateTypeFullUpdate
	}
}

// updateMetadataOnly updates only metadata in the database
func (s *Service) updateMetadataOnly(ctx context.Context, req *ProviderCreationRequest, existingVersion *provider.ProviderVersion, metadataChecksum string) (*SyncResult, error) {
	s.logger.Info("Updating metadata only",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID))

	// Validate categories against allowed list
	allowedCategories, _ := s.providerService.GetDistinctCategories(ctx)
	if err := provider.ValidateCategories(req.Metadata.Categories, allowedCategories); err != nil {
		s.logger.Error("Category validation failed",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Error(err))
		return nil, err
	}

	// Update the provider version with new metadata, explicitly preserving docs fields
	updateData := &provider.ProviderMinorVersion{
		ID:               existingVersion.ID,
		ProviderName:     req.ProviderName,
		Version:          req.Version,
		DisplayName:      req.Metadata.DisplayName,
		Provider:         req.Metadata.Provider,
		Description:      &req.Metadata.Description,
		Categories:       req.Metadata.Categories,
		LogoPath:         &req.Metadata.LogoPath,
		BannerPath:       &req.Metadata.BannerPath,
		MetadataChecksum: &metadataChecksum,
		// Explicitly preserve existing docs-related values
		DocVersion:   existingVersion.DocVersion,   // Preserve existing DocVersion
		DocsChecksum: existingVersion.DocsChecksum, // Preserve existing DocsChecksum
	}

	if _, err := s.providerService.UpsertProviderMinorVersion(ctx, updateData); err != nil {
		s.logger.Error("Metadata update failed",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Error(err))
		return nil, errs.NewInternalError("metadata update failed", map[string]any{"error": err.Error()})
	}

	s.logger.Info("Metadata updated successfully",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID))

	return &SyncResult{
		ProviderName: req.ProviderName,
		Version:      req.Version,
		Status:       "metadata_updated",
	}, nil
}

// createFullUpdate handles the full update case (new provider version with metadata and docs)
func (s *Service) createFullUpdate(ctx context.Context, req *ProviderCreationRequest, docsChecksum, metadataChecksum string) (*SyncResult, error) {
	s.logger.Info("Starting full update process",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID))

	// Step 3: Validate categories against allowed list
	allowedCategories, _ := s.providerService.GetDistinctCategories(ctx)
	if err := provider.ValidateCategories(req.Metadata.Categories, allowedCategories); err != nil {
		s.logger.Error("Category validation failed",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Error(err))
		return nil, err
	}

	s.logger.Info("Categories validated successfully",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID))

	// Step 4: Extract docs.zip to isolated workspace
	s.logger.Info("Extracting docs.zip to workspace",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID))

	workspacePath, err := s.extractDocsZip(req)
	if err != nil {
		s.logger.Error("Docs extraction failed",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Error(err))
		return nil, errs.NewInternalError("docs extraction failed", map[string]any{"error": err.Error()})
	}
	defer s.cleanupWorkspace(workspacePath) // Best effort cleanup

	s.logger.Info("Docs extracted successfully",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID),
		zap.String("workspace_path", workspacePath))

	// Step 5: Validate logo/banner files exist
	if err := s.validateAssetFiles(workspacePath, &req.Metadata); err != nil {
		s.logger.Error("Asset file validation failed",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Error(err))
		return nil, err
	}

	s.logger.Info("Asset files validated successfully",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID))

	// Step 6: Generate index.json
	s.logger.Info("Generating docs index",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID))

	docsIndex, err := s.generateDocsIndex(workspacePath, req.ProviderName, req.Version)
	if err != nil {
		s.logger.Error("Index generation failed",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Error(err))
		return nil, errs.NewInternalError("index generation failed", map[string]any{"error": err.Error()})
	}

	s.logger.Info("Docs index generated successfully",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID),
		zap.Int("docs_count", len(docsIndex.Navigation)))

	// Step 7: Upload to temp Azure Blob storage (outside transaction to avoid resource exhaustion)
	tempBlobPrefix := s.storage.urlService.GenerateTempBlobPrefix(req.RequestID, req.ProviderName, req.Version)
	s.logger.Info("Uploading to temp blob storage",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID),
		zap.String("temp_blob_prefix", tempBlobPrefix))

	if err := s.uploadToTempBlob(ctx, workspacePath, docsIndex, req, tempBlobPrefix); err != nil {
		s.logger.Error("Temp blob upload failed",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Error(err))
		return nil, errs.NewInternalError("temp blob upload failed", map[string]any{"error": err.Error()})
	}

	s.logger.Info("Temp blob upload completed successfully",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID))

	// Step 8: Extract docs content for search indexing
	s.logger.Info("Extracting docs content for search indexing",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID))

	providerDocs, err := s.extractAndProcessDocs(workspacePath)
	if err != nil {
		s.logger.Error("Docs processing failed",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Error(err))
		return nil, errs.NewInternalError("docs processing failed", map[string]any{"error": err.Error()})
	}

	s.logger.Info("Docs content extracted successfully",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID),
		zap.Int("provider_docs_count", len(providerDocs)))

	// Step 9: Atomic DB transaction + Blob promotion
	// DocVersion is calculated inside transaction with locks for safety
	s.logger.Info("Starting atomic DB transaction and blob promotion",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID))

	result, err := s.publishWithTransaction(ctx, req, docsChecksum, metadataChecksum, docsIndex, providerDocs, tempBlobPrefix)
	if err != nil {
		// Cleanup temp directory on failure (best effort) - cleanup entire request temp directory
		tempRequestDir := s.storage.urlService.GenerateRequestTempDir(req.RequestID)
		s.storage.CleanupTempDirectory(ctx, tempRequestDir)
		s.logger.Error("DB transaction and blob promotion failed",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Error(err))
		return nil, err
	}

	// Step 10: Post-commit cleanup (best effort)
	// Use optimized directory cleanup instead of file-by-file cleanup - cleanup entire request temp directory
	tempRequestDir := s.storage.urlService.GenerateRequestTempDir(req.RequestID)
	s.storage.CleanupTempDirectory(ctx, tempRequestDir)
	s.cleanupWorkspace(workspacePath)

	s.logger.Info("Provider minor version published successfully",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID),
		zap.String("status", result.Status))

	return result, nil
}

// extractDocsZip extracts the docs.zip to an isolated workspace with security checks
func (s *Service) extractDocsZip(req *ProviderCreationRequest) (string, *errs.AppError) {
	workspacePath := s.storage.urlService.GenerateWorkspacePath(req.ProviderName, req.Version, req.RequestID)

	// Create workspace directory
	if err := os.MkdirAll(workspacePath, 0755); err != nil {
		return "", errs.NewInternalError("failed to create workspace", map[string]any{"error": err.Error()})
	}

	// Create zip reader from content
	zipReader, err := zip.NewReader(strings.NewReader(req.DocsZip.Content), int64(len(req.DocsZip.Content)))
	if err != nil {
		return "", errs.NewValidationError("failed to create zip reader", map[string]any{"error": err.Error()})
	}

	// Security: Check for zip bomb indicators
	if len(zipReader.File) > constants.MaxZipFileCount {
		return "", errs.NewValidationError("too many files in ZIP archive", map[string]any{"file_count": len(zipReader.File)})
	}

	var totalUncompressedSize uint64
	for _, file := range zipReader.File {
		totalUncompressedSize += file.UncompressedSize64
		if totalUncompressedSize > constants.MaxZipTotalSize {
			return "", errs.NewValidationError("ZIP archive too large when decompressed", map[string]any{"size": totalUncompressedSize})
		}
	}

	// Extract files
	for _, file := range zipReader.File {
		if err := s.extractZipFile(file, workspacePath); err != nil {
			return "", err
		}
	}

	return workspacePath, nil
}

// extractZipFile extracts a single file from zip with security checks
func (s *Service) extractZipFile(file *zip.File, workspacePath string) *errs.AppError {
	// Security: Use centralized path traversal validation
	if validationErr := validation.ValidatePathTraversal(file.Name); validationErr != nil {
		return validationErr
	}

	// Security: Prevent extremely long paths
	if len(file.Name) > constants.MaxFilePathLength {
		return errs.NewValidationError("file path too long", map[string]any{"path": file.Name})
	}

	// Build destination path
	destPath := filepath.Join(workspacePath, file.Name)

	// Security: Double-check the destination is within workspace
	if !strings.HasPrefix(destPath, workspacePath) {
		return errs.NewValidationError("invalid destination path", map[string]any{"path": destPath})
	}

	// Create directory if needed
	if file.FileInfo().IsDir() {
		if err := os.MkdirAll(destPath, 0755); err != nil {
			return errs.NewInternalError("failed to create directory", map[string]any{"error": err.Error()})
		}
		return nil
	}

	// Security: Check individual file size limits
	if file.UncompressedSize64 > constants.MaxZipFileSize {
		return errs.NewValidationError("file too large", map[string]any{
			"filename": file.Name,
			"size":     file.UncompressedSize64,
		})
	}

	// Create parent directory
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return errs.NewInternalError("failed to create directory", map[string]any{"error": err.Error()})
	}

	// Extract file with size limiting
	src, err := file.Open()
	if err != nil {
		return errs.NewInternalError("failed to open zip file", map[string]any{"error": err.Error()})
	}
	defer func() { _ = src.Close() }()

	dest, err := os.Create(destPath)
	if err != nil {
		return errs.NewInternalError("failed to create destination file", map[string]any{"error": err.Error()})
	}
	defer func() { _ = dest.Close() }()

	// Security: Limit copy to prevent zip bombs
	_, err = io.CopyN(dest, src, constants.MaxZipFileSize)
	if err != nil && err != io.EOF {
		return errs.NewInternalError("failed to extract file", map[string]any{"error": err.Error()})
	}

	return nil
}

// validateAssetFiles validates that logo/banner paths from metadata point to existing files
func (s *Service) validateAssetFiles(workspacePath string, metadata *ProviderMetadataRequest) *errs.AppError {
	// Validate logoPath if provided
	if metadata.LogoPath != "" {
		logoFullPath := filepath.Join(workspacePath, metadata.LogoPath)
		if _, err := os.Stat(logoFullPath); os.IsNotExist(err) {
			return errs.NewValidationError("logoPath file does not exist in ZIP", map[string]any{
				"logoPath": metadata.LogoPath,
			})
		}
		// Use centralized validation for image files
		if !s.isValidImageFile(logoFullPath) {
			return errs.NewValidationError("logoPath must be a valid image file", map[string]any{
				"logoPath": metadata.LogoPath,
			})
		}
	}

	// Validate bannerPath if provided
	if metadata.BannerPath != "" {
		bannerFullPath := filepath.Join(workspacePath, metadata.BannerPath)
		if _, err := os.Stat(bannerFullPath); os.IsNotExist(err) {
			return errs.NewValidationError("bannerPath file does not exist in ZIP", map[string]any{
				"bannerPath": metadata.BannerPath,
			})
		}
		// Use centralized validation for image files
		if !s.isValidImageFile(bannerFullPath) {
			return errs.NewValidationError("bannerPath must be a valid image file", map[string]any{
				"bannerPath": metadata.BannerPath,
			})
		}
	}

	return nil
}

// isValidImageFile checks if file is a valid image by reading content and validating MIME type
func (s *Service) isValidImageFile(filePath string) bool {
	// Read file content for MIME detection
	file, err := os.Open(filePath)
	if err != nil {
		s.logger.Error("Failed to open image file for validation", zap.String("path", filePath), zap.Error(err))
		return false
	}
	defer func() { _ = file.Close() }()

	// Read first 512 bytes for MIME detection
	buffer := make([]byte, constants.MimeDetectionBufferSize)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		s.logger.Error("Failed to read image file for MIME detection", zap.String("path", filePath), zap.Error(err))
		return false
	}

	// Create a mock file header for validation
	mockHeader := &multipart.FileHeader{
		Filename: filepath.Base(filePath),
		Size:     int64(n), // Approximate size
	}

	// Use centralized MIME type validation
	detectedMime := validation.DetectMimeType(buffer[:n])
	if validationErr := validation.ValidateFileMimeType(mockHeader, detectedMime); validationErr != nil {
		s.logger.Warn("Image file failed MIME validation",
			zap.String("path", filePath),
			zap.String("detectedMime", detectedMime),
			zap.Error(validationErr))
		return false
	}

	return true
}

// generateDocsIndex generates the navigation index from docs structure
func (s *Service) generateDocsIndex(workspacePath, providerName, version string) (*provider.DocsIndex, *errs.AppError) {
	docsPath := filepath.Join(workspacePath, "docs")
	var markdownFiles []MarkdownFile
	var entryPath string

	// Find all markdown files and parse their frontmatter
	err := filepath.Walk(docsPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		// Only process .md files for navigation
		if filepath.Ext(path) != ".md" {
			return nil
		}

		// Read file content
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		// Parse frontmatter
		frontmatter, _, err := parseFrontmatter(string(content))
		if err != nil {
			return err
		}

		// Resolve title
		resolvedTitle := resolveTitleFromFile(path, frontmatter)

		markdownFiles = append(markdownFiles, MarkdownFile{
			Path:          path,
			Frontmatter:   frontmatter,
			ResolvedTitle: resolvedTitle,
		})

		// Set entry point if this is README.md at root level
		relPath, _ := filepath.Rel(docsPath, path)
		if strings.ToLower(filepath.Base(path)) == "readme.md" && filepath.Dir(relPath) == "." {
			entryPath = "docs/" + relPath
		}

		return nil
	})

	if err != nil {
		return nil, errs.NewInternalError("failed to walk docs directory", map[string]any{"error": err.Error()})
	}

	// Generate navigation structure
	navigation := generateNavigationFromFiles(markdownFiles, docsPath)

	// Default entry point if not set
	if entryPath == "" && len(navigation) > 0 && navigation[0].Type == "file" {
		entryPath = navigation[0].Path
	}

	return &provider.DocsIndex{
		Provider:   providerName,
		Version:    version,
		Entry:      entryPath,
		Navigation: navigation,
	}, nil
}

// extractAndProcessDocs extracts markdown content for provider_docs table
func (s *Service) extractAndProcessDocs(workspacePath string) ([]provider.ProviderDoc, *errs.AppError) {
	docsPath := filepath.Join(workspacePath, "docs")
	var providerDocs []provider.ProviderDoc

	err := filepath.Walk(docsPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		// Only process .md files
		if filepath.Ext(path) != ".md" {
			return nil
		}

		// Read file content
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		// Parse frontmatter and extract content
		frontmatter, markdownContent, err := parseFrontmatter(string(content))
		if err != nil {
			return err
		}

		// Extract plain text from markdown
		extractedText := ExtractPlainText(markdownContent)

		// Resolve title for page name
		resolvedTitle := resolveTitleFromFile(path, frontmatter)

		// Generate content URL (relative to blob root)
		relPath, err := filepath.Rel(docsPath, path)
		if err != nil {
			return err
		}
		contentURL := fmt.Sprintf("docs/%s", relPath)

		providerDocs = append(providerDocs, provider.ProviderDoc{
			Page:          resolvedTitle,
			ContentURL:    contentURL,
			ExtractedText: &extractedText,
		})

		return nil
	})

	if err != nil {
		return nil, errs.NewInternalError("failed to process docs files", map[string]any{"error": err.Error()})
	}

	return providerDocs, nil
}

// uploadToTempBlob uploads extracted files, index, and assets to temp blob storage
// This happens OUTSIDE the database transaction to avoid resource exhaustion
// Uses optimized ADLS Gen2 directory upload for better performance
func (s *Service) uploadToTempBlob(ctx context.Context, workspacePath string, docsIndex *provider.DocsIndex, req *ProviderCreationRequest, tempPrefix string) *errs.AppError {
	s.logger.Info("Uploading files to temporary storage using directory upload",
		zap.String("temp_prefix", tempPrefix),
		zap.String("request_id", req.RequestID),
		zap.String("workspace_path", workspacePath))

	// Generate index.json and write to workspace before bulk upload
	indexJSON, err := json.Marshal(docsIndex)
	if err != nil {
		return errs.NewInternalError("failed to marshal docs index", map[string]any{"error": err.Error()})
	}

	// Write index.json to workspace root for bulk upload
	indexPath := filepath.Join(workspacePath, "index.json")
	if err := os.WriteFile(indexPath, indexJSON, 0644); err != nil {
		return errs.NewInternalError("failed to write index.json to workspace", map[string]any{"error": err.Error()})
	}

	// Use optimized directory upload instead of file-by-file upload
	// This uploads the entire workspace directory structure in a single operation
	// Use the same tempPrefix that was passed in to ensure consistency
	if err := s.storage.UploadDirectory(ctx, workspacePath, tempPrefix); err != nil {
		return errs.NewInternalError("failed to upload workspace directory", map[string]any{
			"error":          err.Error(),
			"workspace_path": workspacePath,
			"temp_prefix":    tempPrefix,
		})
	}

	s.logger.Info("Successfully uploaded workspace directory to temporary storage",
		zap.String("temp_prefix", tempPrefix),
		zap.String("workspace_path", workspacePath))

	return nil
}

// publishWithTransaction performs the database update and blob promotion in a single atomic operation
// The blob promotion happens within the transaction to ensure consistency
func (s *Service) publishWithTransaction(ctx context.Context, req *ProviderCreationRequest, docsChecksum, metadataChecksum string, docsIndex *provider.DocsIndex, providerDocs []provider.ProviderDoc, tempBlobPrefix string) (*SyncResult, *errs.AppError) {
	// PHASE 2: TRANSACTION - Fast atomic operations only
	// Create transaction context with timeout
	txCtx, cancel := context.WithTimeout(ctx, constants.TransactionTimeout)
	defer cancel()

	// Start transaction
	tx, err := s.providerService.BeginTx(txCtx)
	if err != nil {
		s.logger.Error("Failed to start database transaction",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.Error(err))
		return nil, errs.NewInternalError("failed to start transaction", map[string]any{"error": err.Error()})
	}
	defer func() { _ = tx.Rollback(txCtx) }()

	// Acquire advisory lock (prevents concurrent uploads for same provider+version)
	if err := s.providerService.AcquireAdvisoryLock(txCtx, tx, req.ProviderName, req.Version); err != nil {
		s.logger.Error("Failed to acquire advisory lock",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.Error(err))
		return nil, errs.NewInternalError("failed to acquire lock", map[string]any{"error": err.Error()})
	}

	// Calculate nextDocVersion
	var nextDocVersion int32
	var existingDocVersion int32
	existingVersion, err := s.providerService.GetProviderVersion(txCtx, req.ProviderName, req.Version)
	if err != nil {
		// Check if it's a not found error
		if appErr, ok := err.(*errs.AppError); ok && appErr.HTTPStatus == constants.HTTPStatusNotFound {
			nextDocVersion = 1 // First upload
			existingDocVersion = 0
		} else {
			return nil, errs.NewInternalError("failed to get provider version", map[string]any{"error": err.Error()})
		}
	} else {
		nextDocVersion = existingVersion.DocVersion + 1
		existingDocVersion = existingVersion.DocVersion
	}

	s.logger.Info("Calculated next docVersion",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.Int32("existing_doc_version", existingDocVersion),
		zap.Int32("next_doc_version", nextDocVersion))

	// Build final blob path with docVersion
	finalBlobPrefix := s.storage.urlService.GenerateDocsPathWithVersion(req.ProviderName, req.Version, nextDocVersion)

	// Check for orphaned docVersion (self-healing from previous failed upload)
	exists, err := s.storage.PathPrefixExists(txCtx, finalBlobPrefix)
	if err != nil {
		return nil, errs.NewInternalError("failed to check for orphaned blobs", map[string]any{"error": err.Error()})
	}
	if exists {
		s.logger.Warn("Orphaned docVersion detected, cleaning before promotion",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.Int32("doc_version", nextDocVersion),
			zap.String("path", finalBlobPrefix))

		// Delete orphaned directory synchronously using optimized recursive delete
		if err := s.storage.DeleteDirectoryRecursive(txCtx, finalBlobPrefix); err != nil {
			s.logger.Error("Failed to cleanup orphaned docVersion",
				zap.String("path", finalBlobPrefix),
				zap.Error(err))
			return nil, errs.NewInternalError("failed to cleanup orphaned directory", map[string]any{"error": err.Error()})
		}
	}

	var logoPath, bannerPath *string
	if req.Metadata.LogoPath != "" {
		logoPath = &req.Metadata.LogoPath
	}
	if req.Metadata.BannerPath != "" {
		bannerPath = &req.Metadata.BannerPath
	}

	// Create the provider minor version object
	providerMinorVersion := &provider.ProviderMinorVersion{
		ProviderName:     req.ProviderName,
		Version:          req.Version,
		DocVersion:       nextDocVersion,
		DisplayName:      req.Metadata.DisplayName,
		Provider:         req.Metadata.Provider,
		Description:      &req.Metadata.Description,
		Categories:       req.Metadata.Categories,
		LogoPath:         logoPath,
		BannerPath:       bannerPath,
		DocsChecksum:     &docsChecksum,
		MetadataChecksum: &metadataChecksum,
		DocsIndex:        docsIndex,
	}

	// Upsert the provider minor version within transaction
	providerVersion, err := s.providerService.UpsertProviderMinorVersionTx(txCtx, tx, providerMinorVersion)
	if err != nil {
		s.logger.Error("Failed to upsert provider minor version",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.Error(err))
		return nil, errs.NewInternalError("failed to upsert provider minor version", map[string]any{"error": err.Error()})
	}

	// Delete existing provider_docs for this version within transaction
	if err := s.providerService.DeleteProviderDocsByVersionIDTx(txCtx, tx, providerVersion.ID); err != nil {
		s.logger.Error("Failed to delete existing provider docs",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.Int32("version_id", providerVersion.ID),
			zap.Error(err))
		return nil, errs.NewInternalError("failed to delete existing provider docs", map[string]any{"error": err.Error()})
	}

	// Insert new provider_docs within transaction
	for _, doc := range providerDocs {
		doc.ProviderMinorVersionID = providerVersion.ID
		if _, err := s.providerService.UpsertProviderDocTx(txCtx, tx, &doc); err != nil {
			s.logger.Error("Failed to upsert provider doc",
				zap.String("provider_name", req.ProviderName),
				zap.String("version", req.Version),
				zap.String("page", doc.Page),
				zap.Error(err))
			return nil, errs.NewInternalError("failed to upsert provider doc", map[string]any{
				"page":  doc.Page,
				"error": err.Error(),
			})
		}
	}

	// Promote directory (atomic move operation with timeout)
	promotionCtx, pCancel := context.WithTimeout(txCtx, constants.BlobPromotionTimeout)
	defer pCancel()

	promotionSucceeded := false
	if err := s.storage.PromoteBlobs(promotionCtx, tempBlobPrefix, finalBlobPrefix); err != nil {
		s.logger.Error("Failed to promote directory",
			zap.String("temp_prefix", tempBlobPrefix),
			zap.String("final_prefix", finalBlobPrefix),
			zap.Error(err))
		return nil, errs.NewInternalError("directory promotion failed", map[string]any{"error": err.Error()})
	}
	promotionSucceeded = true

	// Small delay to ensure Azure Blob Storage consistency
	time.Sleep(constants.AzureConsistencyDelay)

	// Validate promotion completed successfully
	validationCtx, vCancel := context.WithTimeout(txCtx, constants.BlobValidationTimeout)
	defer vCancel()

	requiredFiles := []string{
		"index.json",
	}
	if req.Metadata.LogoPath != "" {
		requiredFiles = append(requiredFiles, req.Metadata.LogoPath)
	}
	if req.Metadata.BannerPath != "" {
		requiredFiles = append(requiredFiles, req.Metadata.BannerPath)
	}

	if err := s.storage.ValidatePromotionComplete(validationCtx, finalBlobPrefix, requiredFiles); err != nil {
		s.logger.Error("Promotion validation failed - incomplete upload",
			zap.String("final_prefix", finalBlobPrefix),
			zap.Error(err))
		return nil, errs.NewInternalError("incomplete promotion", map[string]any{"error": err.Error()})
	}

	s.logger.Info("Promotion validation passed - all files present")

	// Commit the transaction - all operations succeed or all fail atomically
	if err = tx.Commit(txCtx); err != nil {
		s.logger.Error("Failed to commit database transaction",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.Error(err))

		// CRITICAL: Promotion succeeded but commit failed - cleanup orphaned directory synchronously
		if promotionSucceeded {
			s.logger.Error("CRITICAL: Cleaning up orphaned directory after commit failure",
				zap.String("final_prefix", finalBlobPrefix))

			cleanupCtx, cCancel := context.WithTimeout(context.Background(), constants.SyncCleanupTimeout)
			defer cCancel()

			if cleanupErr := s.storage.DeleteDirectoryRecursive(cleanupCtx, finalBlobPrefix); cleanupErr != nil {
				s.logger.Error("ALERT: Failed to cleanup orphaned directory - manual intervention needed",
					zap.String("path", finalBlobPrefix),
					zap.Error(cleanupErr))
			}
		}

		return nil, errs.NewInternalError("failed to commit transaction", map[string]any{"error": err.Error()})
	}

	s.logger.Info("Transaction committed successfully",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.Int32("doc_version", nextDocVersion))

	// Schedule async cleanup of old docVersions
	if cleanupQueue := GetCleanupQueue(); cleanupQueue != nil {
		cleanupQueue.Schedule(CleanupTask{
			ProviderName:        req.ProviderName,
			Version:             req.Version,
			CommittedDocVersion: nextDocVersion,
			GracePeriod:         constants.CleanupGracePeriod,
		})
	}

	return &SyncResult{
		ProviderName: req.ProviderName,
		Version:      req.Version,
		Status:       "published",
	}, nil
}

// cleanupWorkspace removes the temporary workspace
func (s *Service) cleanupWorkspace(workspacePath string) {
	if err := os.RemoveAll(workspacePath); err != nil {
		// Log error but don't fail the request - cleanup is best-effort
		s.logger.Warn("Failed to cleanup workspace directory",
			zap.String("path", workspacePath),
			zap.Error(err))
	}
}

// ReleaseProviderVersion handles provider release notifications
// This method stores the provider definition when a provider module is released
func (s *Service) ReleaseProviderVersion(ctx context.Context, providerName, version, definitionYAML, requestID string) error {
	s.logger.Info("Processing provider release",
		zap.String("provider_name", providerName),
		zap.String("version", version),
		zap.String("request_id", requestID),
		zap.Int("definition_size", len(definitionYAML)))

	// Delegate to provider service for release processing
	err := s.providerService.ReleaseProviderVersion(ctx, providerName, version, definitionYAML, requestID)
	if err != nil {
		s.logger.Error("Provider release processing failed",
			zap.String("provider_name", providerName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		return err
	}

	s.logger.Info("Provider release processing completed successfully",
		zap.String("provider_name", providerName),
		zap.String("version", version),
		zap.String("request_id", requestID))

	return nil
}
