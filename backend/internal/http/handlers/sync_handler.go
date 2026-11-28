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

	"github.com/wso2/policyhub/internal/constants"
	"github.com/wso2/policyhub/internal/errs"
	"github.com/wso2/policyhub/internal/http/dto"
	"github.com/wso2/policyhub/internal/http/middleware"
	"github.com/wso2/policyhub/internal/logging"
	"github.com/wso2/policyhub/internal/sync"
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

// CreatePolicyVersion handles POST /policies/{name}/versions/{version}
// This is the main policy creation endpoint that handles metadata and docs zip
func (h *SyncHandler) CreatePolicyVersion(c *gin.Context) {
	// Extract and validate parameters
	policyName := c.Param("name")
	version := c.Param("version") // This is minor version (x.x) from URL
	requestID := middleware.GetRequestID(c)

	// Validate request
	if err := sync.ValidatePolicyCreationRequest(c); err != nil {
		h.logger.Error("Policy creation request validation failed",
			zap.String("policy_name", policyName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	// Parse request directly in handler (presentation layer responsibility)
	req, err := h.parseMultipartPolicyRequest(c, policyName, version)
	if err != nil {
		h.logger.Warn("Request parsing failed",
			zap.String("policy_name", policyName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	// Log the operation start
	h.logger.Info("Policy creation request received",
		zap.String("policy_name", policyName),
		zap.String("version", version),
		zap.String("provider", req.Metadata.Provider),
		zap.String("request_id", req.RequestID))

	// Delegate to service layer for business logic
	result, serviceErr := h.syncService.CreatePolicy(c.Request.Context(), req)
	if serviceErr != nil {
		h.logger.Error("Policy creation failed",
			zap.String("policy_name", policyName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(serviceErr))
		_ = c.Error(serviceErr)
		return
	}

	// Success response
	response := dto.SyncResponseDTO{
		PolicyName: result.PolicyName,
		Version:    version, // Return original minor version in response
		Status:     result.Status,
	}

	h.logger.Info("Policy creation completed successfully",
		zap.String("policy_name", result.PolicyName),
		zap.String("version", version),
		zap.String("request_id", requestID),
		zap.String("status", result.Status))

	middleware.SendSuccess(c, response)
}

// parseMetadataJSON parses metadata JSON from form data
func parseMetadataJSON(metadataJSON string) (*sync.PolicyMetadataRequest, *errs.AppError) {
	if metadataJSON == "" {
		return nil, errs.NewValidationError("metadata is required", nil)
	}

	var metadata sync.PolicyMetadataRequest
	if err := json.Unmarshal([]byte(metadataJSON), &metadata); err != nil {
		return nil, errs.NewValidationError("invalid metadata JSON format", map[string]any{
			"error": err.Error(),
		})
	}

	return &metadata, nil
}

// parseMultipartPolicyRequest parses HTTP multipart form directly in handler
func (h *SyncHandler) parseMultipartPolicyRequest(c *gin.Context, policyName, version string) (*sync.PolicyCreationRequest, *errs.AppError) {
	// Parse multipart form
	if parseErr := c.Request.ParseMultipartForm(constants.PolicyCreationMultipartLimit); parseErr != nil { // 100MB limit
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

	// Parse docs zip file
	docsFileHeader, formErr := c.FormFile("docs")
	if formErr != nil {
		return nil, errs.NewValidationError("docs zip file is required", map[string]any{
			"error": formErr.Error(),
		})
	}

	docsContent, readErr := h.readFileContent(docsFileHeader)
	if readErr != nil {
		return nil, readErr
	}

	// Generate request ID for temp blob naming
	requestID := middleware.GetRequestID(c)

	// Build request object
	req := &sync.PolicyCreationRequest{
		PolicyName: policyName,
		Version:    version,
		Metadata:   *metadata,
		DocsZip: sync.FileData{
			Filename: docsFileHeader.Filename,
			Content:  docsContent,
			Size:     docsFileHeader.Size,
		},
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

// ReleasePolicyVersion handles POST /policies/{name}/versions/{version}/release
// This endpoint notifies the backend when a policy module is released with its definition
func (h *SyncHandler) ReleasePolicyVersion(c *gin.Context) {
	policyName := c.Param("name")
	version := c.Param("version") // This should be patch version (x.x.x) for release
	requestID := middleware.GetRequestID(c)

	// Validate request
	if err := sync.ValidatePolicyReleaseRequest(c); err != nil {
		h.logger.Error("Policy release request validation failed",
			zap.String("policy_name", policyName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	h.logger.Info("Policy release request received",
		zap.String("policy_name", policyName),
		zap.String("version", version),
		zap.String("request_id", requestID))

	// Parse multipart form
	if err := c.Request.ParseMultipartForm(constants.PolicyReleaseMultipartLimit); err != nil { // 10MB limit
		h.logger.Warn("Failed to parse multipart form",
			zap.String("policy_name", policyName),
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
			zap.String("policy_name", policyName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		_ = c.Error(errs.NewValidationError("definition file is required", map[string]any{
			"error": err.Error(),
		}))
		return
	}

	h.logger.Info("Definition file received",
		zap.String("policy_name", policyName),
		zap.String("version", version),
		zap.String("request_id", requestID),
		zap.String("filename", definitionFileHeader.Filename),
		zap.Int64("file_size", definitionFileHeader.Size))

	// Read definition content
	definitionContent, readErr := h.readFileContent(definitionFileHeader)
	if readErr != nil {
		h.logger.Error("Failed to read definition file content",
			zap.String("policy_name", policyName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.String("filename", definitionFileHeader.Filename),
			zap.Error(readErr))
		_ = c.Error(readErr)
		return
	}

	h.logger.Info("Definition file content read successfully",
		zap.String("policy_name", policyName),
		zap.String("version", version),
		zap.String("request_id", requestID),
		zap.Int("content_length", len(definitionContent)))

	// Validate YAML syntax
	var yamlData interface{}
	if err := yaml.Unmarshal([]byte(definitionContent), &yamlData); err != nil {
		h.logger.Error("Invalid YAML syntax in definition file",
			zap.String("policy_name", policyName),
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
		zap.String("policy_name", policyName),
		zap.String("version", version),
		zap.String("request_id", requestID))

	// Delegate to service layer for policy release processing
	err = h.syncService.ReleasePolicyVersion(c.Request.Context(), policyName, version, definitionContent, requestID)
	if err != nil {
		h.logger.Error("Policy release failed",
			zap.String("policy_name", policyName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	response := dto.SyncResponseDTO{
		PolicyName: policyName,
		Version:    version,
		Status:     "released",
	}

	h.logger.Info("Policy release completed successfully",
		zap.String("policy_name", policyName),
		zap.String("version", version),
		zap.String("request_id", requestID),
		zap.String("status", response.Status))

	middleware.SendSuccess(c, response)
}
