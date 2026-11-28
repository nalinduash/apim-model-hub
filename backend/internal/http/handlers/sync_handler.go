/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package handlers

import (
	"encoding/json"
	"io"
	"mime/multipart"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"

	"github.com/wso2/modelhub/internal/constants"
	"github.com/wso2/modelhub/internal/errs"
	"github.com/wso2/modelhub/internal/http/dto"
	"github.com/wso2/modelhub/internal/http/middleware"
	"github.com/wso2/modelhub/internal/logging"
	"github.com/wso2/modelhub/internal/sync"
)

// SyncHandler handles sync operations - thin layer that delegates to services
type SyncHandler struct {
	syncService *sync.Service
	logger      *logging.Logger
}

// NewSyncHandler creates a new sync handler
func NewSyncHandler(syncService *sync.Service, logger *logging.Logger) *SyncHandler {
	return &SyncHandler{
		syncService: syncService,
		logger:      logger,
	}
}

// CreateProviderVersion handles POST /providers/{name}/versions/{version}
// This is the main provider creation endpoint that handles metadata, models file and icon
func (h *SyncHandler) CreateProviderVersion(c *gin.Context) {
	// Extract and validate parameters
	providerName := c.Param("name")
	version := c.Param("version") // This is minor version (x.x) from URL
	requestID := middleware.GetRequestID(c)

	// Validate request
	if err := sync.ValidateProviderCreationRequest(c); err != nil {
		h.logger.Error("Provider creation request validation failed",
			zap.String("provider_name", providerName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	// Parse request directly in handler (presentation layer responsibility)
	req, err := h.parseMultipartProviderRequest(c, providerName, version)
	if err != nil {
		h.logger.Warn("Request parsing failed",
			zap.String("provider_name", providerName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	// Log the operation start
	h.logger.Info("Provider creation request received",
		zap.String("provider_name", providerName),
		zap.String("version", version),
		zap.String("provider", req.Metadata.Provider),
		zap.String("request_id", req.RequestID))

	// Delegate to service layer for business logic
	result, serviceErr := h.syncService.CreateProvider(c.Request.Context(), req)
	if serviceErr != nil {
		h.logger.Error("Provider creation failed",
			zap.String("provider_name", providerName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(serviceErr))
		_ = c.Error(serviceErr)
		return
	}

	// Success response
	response := dto.SyncResponseDTO{
		ProviderName: result.ProviderName,
		Version:      version, // Return original minor version in response
		Status:       result.Status,
	}

	h.logger.Info("Provider creation completed successfully",
		zap.String("provider_name", result.ProviderName),
		zap.String("version", version),
		zap.String("request_id", requestID),
		zap.String("status", result.Status))

	middleware.SendSuccess(c, response)
}

// parseMetadataJSON parses metadata JSON from form data
func parseMetadataJSON(metadataJSON string) (*sync.ProviderMetadataRequest, *errs.AppError) {
	if metadataJSON == "" {
		return nil, errs.NewValidationError("metadata is required", nil)
	}

	var metadata sync.ProviderMetadataRequest
	if err := json.Unmarshal([]byte(metadataJSON), &metadata); err != nil {
		return nil, errs.NewValidationError("invalid metadata JSON format", map[string]any{
			"error": err.Error(),
		})
	}

	return &metadata, nil
}

// parseMultipartProviderRequest parses HTTP multipart form directly in handler
func (h *SyncHandler) parseMultipartProviderRequest(c *gin.Context, providerName, version string) (*sync.ProviderCreationRequest, *errs.AppError) {
	// Parse multipart form
	if parseErr := c.Request.ParseMultipartForm(constants.ProviderCreationMultipartLimit); parseErr != nil { // 100MB limit
		return nil, errs.NewValidationError("failed to parse multipart form", map[string]any{
			"error": parseErr.Error(),
		})
	}

	// Parse metadata JSON
	metadataJSON := c.PostForm("metadata")
	metadata, validationErr := parseMetadataJSON(metadataJSON)
	if validationErr != nil {
		return nil, validationErr
	}

	// Parse models file
	modelsFileHeader, formErr := c.FormFile("models")
	if formErr != nil {
		return nil, errs.NewValidationError("models file is required", map[string]any{
			"error": formErr.Error(),
		})
	}

	modelsContent, readErr := h.readFileContent(modelsFileHeader)
	if readErr != nil {
		return nil, readErr
	}

	// Parse icon file (optional)
	var iconFile *sync.FileData
	if iconFileHeader, err := c.FormFile("icon"); err == nil {
		iconContent, readErr := h.readFileContent(iconFileHeader)
		if readErr != nil {
			return nil, readErr
		}
		iconFile = &sync.FileData{
			Filename: iconFileHeader.Filename,
			Content:  iconContent,
			Size:     iconFileHeader.Size,
		}
	}

	// Get request ID for tracing
	requestID := middleware.GetRequestID(c)

	// Build request object
	req := &sync.ProviderCreationRequest{
		ProviderName: providerName,
		Version:      version,
		Metadata:     *metadata,
		ModelsFile: sync.FileData{
			Filename: modelsFileHeader.Filename,
			Content:  modelsContent,
			Size:     modelsFileHeader.Size,
		},
		IconFile:  iconFile,
		RequestID: requestID,
	}

	// Validate the complete request using model validation
	if err := req.Validate(); err != nil {
		return nil, err
	}

	return req, nil
}

// readFileContent safely reads content from a multipart file header
func (h *SyncHandler) readFileContent(fileHeader *multipart.FileHeader) (string, *errs.AppError) {
	if fileHeader == nil {
		return "", errs.NewValidationError("file header is nil", nil)
	}

	f, err := fileHeader.Open()
	if err != nil {
		return "", errs.NewValidationError("failed to open file", map[string]any{
			"filename": fileHeader.Filename,
			"error":    err.Error(),
		})
	}
	defer func() { _ = f.Close() }()

	content, err := io.ReadAll(f)
	if err != nil {
		return "", errs.NewValidationError("failed to read file content", map[string]any{
			"filename": fileHeader.Filename,
			"error":    err.Error(),
		})
	}

	return string(content), nil
}

// ReleaseProviderVersion handles POST /providers/{name}/versions/{version}/release
// This endpoint notifies the backend when a provider module is released with its definition and templates
func (h *SyncHandler) ReleaseProviderVersion(c *gin.Context) {
	providerName := c.Param("name")
	version := c.Param("version") // This should be patch version (x.x.x) for release
	requestID := middleware.GetRequestID(c)

	// Validate request
	if err := sync.ValidateProviderReleaseRequest(c); err != nil {
		h.logger.Error("Provider release request validation failed",
			zap.String("provider_name", providerName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	h.logger.Info("Provider release request received",
		zap.String("provider_name", providerName),
		zap.String("version", version),
		zap.String("request_id", requestID))

	// Parse multipart form
	if err := c.Request.ParseMultipartForm(constants.ProviderReleaseMultipartLimit); err != nil { // 10MB limit
		h.logger.Warn("Failed to parse multipart form",
			zap.String("provider_name", providerName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		_ = c.Error(errs.NewValidationError("failed to parse multipart form", map[string]any{
			"error": err.Error(),
		}))
		return
	}

	// Parse definition file
	definitionFileHeader, err := c.FormFile("definition")
	if err != nil {
		h.logger.Warn("Definition file missing in release request",
			zap.String("provider_name", providerName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		_ = c.Error(errs.NewValidationError("definition file is required", map[string]any{
			"error": err.Error(),
		}))
		return
	}

	h.logger.Info("Definition file received",
		zap.String("provider_name", providerName),
		zap.String("version", version),
		zap.String("request_id", requestID),
		zap.String("filename", definitionFileHeader.Filename),
		zap.Int64("file_size", definitionFileHeader.Size))

	// Read definition content
	definitionContent, readErr := h.readFileContent(definitionFileHeader)
	if readErr != nil {
		h.logger.Error("Failed to read definition file content",
			zap.String("provider_name", providerName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.String("filename", definitionFileHeader.Filename),
			zap.Error(readErr))
		_ = c.Error(readErr)
		return
	}

	h.logger.Info("Definition file content read successfully",
		zap.String("provider_name", providerName),
		zap.String("version", version),
		zap.String("request_id", requestID),
		zap.Int("content_length", len(definitionContent)))

	// Validate YAML syntax
	var yamlData interface{}
	if err := yaml.Unmarshal([]byte(definitionContent), &yamlData); err != nil {
		h.logger.Error("Invalid YAML syntax in definition file",
			zap.String("provider_name", providerName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.String("filename", definitionFileHeader.Filename),
			zap.Error(err))
		_ = c.Error(errs.NewValidationError("invalid YAML syntax in definition file", map[string]any{
			"filename": definitionFileHeader.Filename,
			"error":    err.Error(),
		}))
		return
	}

	h.logger.Info("YAML validation successful",
		zap.String("provider_name", providerName),
		zap.String("version", version),
		zap.String("request_id", requestID))

	// Parse gateway template file
	gatewayTemplateFileHeader, err := c.FormFile("gatewayTemplate")
	if err != nil {
		_ = c.Error(errs.NewValidationError("gateway template file is required", map[string]any{
			"error": err.Error(),
		}))
		return
	}

	gatewayTemplateContent, readErr := h.readFileContent(gatewayTemplateFileHeader)
	if readErr != nil {
		_ = c.Error(readErr)
		return
	}

	// Validate YAML syntax
	var gatewayTemplateData interface{}
	if err := yaml.Unmarshal([]byte(gatewayTemplateContent), &gatewayTemplateData); err != nil {
		h.logger.Error("Invalid YAML syntax in gateway template file",
			zap.String("provider_name", providerName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.String("filename", gatewayTemplateFileHeader.Filename),
			zap.Error(err))
		_ = c.Error(errs.NewValidationError("invalid YAML syntax in gateway template file", map[string]any{
			"filename": gatewayTemplateFileHeader.Filename,
			"error":    err.Error(),
		}))
		return
	}

	// Parse platform template file (optional)
	var platformTemplate json.RawMessage
	if platformTemplateFileHeader, err := c.FormFile("platformTemplate"); err == nil {
		platformTemplateContent, readErr := h.readFileContent(platformTemplateFileHeader)
		if readErr != nil {
			_ = c.Error(readErr)
			return
		}

		// Validate JSON syntax
		if !json.Valid([]byte(platformTemplateContent)) {
			h.logger.Error("Invalid JSON syntax in platform template file",
				zap.String("provider_name", providerName),
				zap.String("version", version),
				zap.String("request_id", requestID),
				zap.String("filename", platformTemplateFileHeader.Filename))
			_ = c.Error(errs.NewValidationError("invalid JSON syntax in platform template file", map[string]any{
				"filename": platformTemplateFileHeader.Filename,
			}))
			return
		}
		platformTemplate = json.RawMessage(platformTemplateContent)
	}

	// Delegate to service layer for provider release processing
	err = h.syncService.ReleaseProviderVersion(c.Request.Context(), providerName, version, definitionContent, gatewayTemplateContent, platformTemplate, requestID)
	if err != nil {
		h.logger.Error("Provider release failed",
			zap.String("provider_name", providerName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	response := dto.SyncResponseDTO{
		ProviderName: providerName,
		Version:      version,
		Status:       "released",
	}

	h.logger.Info("Provider release completed successfully",
		zap.String("provider_name", providerName),
		zap.String("version", version),
		zap.String("request_id", requestID),
		zap.String("status", response.Status))

	middleware.SendSuccess(c, response)
}
