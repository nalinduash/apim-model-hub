/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package validation

import (
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/wso2/modelhub/internal/constants"
	"github.com/wso2/modelhub/internal/errs"
)

// DetectMimeType detects the MIME type from the buffer
func DetectMimeType(buffer []byte) string {
	mimeType := http.DetectContentType(buffer)
	return strings.Split(mimeType, ";")[0]
}

// MIME type prefixes for validation
const (
	MIMEExecutableKeyword = "executable"
	MIMEXExecutableType   = "application/x-executable"
)

// Valid MIME types for file extensions
var ValidMimeTypes = map[string][]string{
	".gif":  {"image/gif", "text/plain"},
	".jpg":  {"image/jpeg", "text/plain"},
	".jpeg": {"image/jpeg", "text/plain"},
	".png":  {"image/png", "text/plain"},
	".svg":  {"image/svg+xml", "text/plain"},
	".webp": {"image/webp", "text/plain"},
	".ico":  {"image/x-icon", "text/plain"},
	".txt":  {"text/plain"},
	".md":   {"text/markdown", "text/plain"},
	".yaml": {"application/x-yaml", "text/plain"},
	".yml":  {"application/x-yaml", "text/plain"},
	".json": {"application/json", "text/plain"},
	".zip":  {"application/zip"},
}

// ValidateUploadedFile validates an uploaded file for size, extension, and delegates content validation
func ValidateUploadedFile(file interface{}, expectedExts []string, maxSize int64) *errs.AppError {
	fileHeader, ok := file.(*multipart.FileHeader)
	if !ok {
		return errs.NewValidationError("invalid file type", nil)
	}

	// Check file size
	if fileHeader.Size > maxSize {
		return errs.NewValidationError("file size exceeds limit", map[string]any{
			"size":     fileHeader.Size,
			"max_size": maxSize,
			"filename": fileHeader.Filename,
		})
	}

	// Check file extension against allowed extensions
	if len(expectedExts) > 0 {
		fileExt := strings.ToLower(filepath.Ext(fileHeader.Filename))
		allowed := false
		for _, expectedExt := range expectedExts {
			if fileExt == strings.ToLower(expectedExt) {
				allowed = true
				break
			}
		}
		if !allowed {
			return errs.NewValidationError("invalid file extension", map[string]any{
				"filename": fileHeader.Filename,
				"expected": expectedExts,
			})
		}
	}

	// Validate file content (MIME type and security checks)
	return ValidateFileContent(fileHeader)
}

// ValidateFileContent validates the MIME type and security of the file content
func ValidateFileContent(fileHeader *multipart.FileHeader) *errs.AppError {
	// Check for path traversal attacks
	if err := ValidatePathTraversal(fileHeader.Filename); err != nil {
		return err
	}

	// Open file for reading
	f, err := fileHeader.Open()
	if err != nil {
		return errs.NewValidationError("failed to open file for validation", map[string]any{
			"filename": fileHeader.Filename,
			"error":    err.Error(),
		})
	}
	defer func() { _ = f.Close() }()

	// Read first bytes for MIME detection
	buffer := make([]byte, constants.MimeDetectionBufferSize)
	n, err := f.Read(buffer)
	if err != nil && err != io.EOF {
		return errs.NewValidationError("failed to read file for MIME detection", map[string]any{
			"filename": fileHeader.Filename,
			"error":    err.Error(),
		})
	}

	// Detect MIME type once
	detectedMime := DetectMimeType(buffer[:n])

	// Validate MIME type based on file extension
	if err := ValidateFileMimeType(fileHeader, detectedMime); err != nil {
		return err
	}

	// Check for potentially dangerous files
	if strings.Contains(detectedMime, MIMEExecutableKeyword) || detectedMime == MIMEXExecutableType {
		return errs.NewValidationError("executable files are not allowed", map[string]any{
			"filename":      fileHeader.Filename,
			"detected_mime": detectedMime,
		})
	}

	return nil
}

// ValidatePathTraversal checks for path traversal attacks in filenames
func ValidatePathTraversal(filename string) *errs.AppError {
	// Check for directory traversal patterns
	if strings.Contains(filename, "..") {
		return errs.NewValidationError("filename contains invalid path characters (..)", map[string]any{
			"filename": filename,
		})
	}

	// Check for absolute paths (starting with / or \)
	if strings.HasPrefix(filename, "/") || strings.HasPrefix(filename, "\\") {
		return errs.NewValidationError("filename is an absolute path", map[string]any{
			"filename": filename,
		})
	}

	// Additional checks for suspicious patterns
	if strings.HasPrefix(filename, ".") && !strings.HasPrefix(filename, "./") && filename != "." {
		return errs.NewValidationError("filename starts with dot", map[string]any{
			"filename": filename,
		})
	}

	return nil
}

// ValidateFileMimeType validates the MIME type of a file based on its extension
func ValidateFileMimeType(fileHeader *multipart.FileHeader, detectedMime string) *errs.AppError {
	// Get file extension
	fileExt := strings.ToLower(filepath.Ext(fileHeader.Filename))

	// Check if extension is supported
	allowedMimes, exists := ValidMimeTypes[fileExt]
	if !exists {
		return errs.NewValidationError("unsupported file extension for validation", map[string]any{
			"extension": fileExt,
		})
	}

	// Validate MIME type
	for _, allowedMime := range allowedMimes {
		if detectedMime == allowedMime {
			return nil
		}
	}

	return errs.NewValidationError("invalid MIME type for file", map[string]any{
		"filename":      fileHeader.Filename,
		"detected_mime": detectedMime,
		"expected":      allowedMimes,
	})
}
