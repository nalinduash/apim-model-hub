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
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/wso2/modelhub/internal/constants"
	"github.com/wso2/modelhub/internal/errs"
	"github.com/wso2/modelhub/internal/validation"
)

// ValidateProviderCreationRequest validates the request for provider creation
// Checks Content-Type for multipart/form-data and required form fields
func ValidateProviderCreationRequest(c *gin.Context) *errs.AppError {
	contentType := c.GetHeader("Content-Type")
	if !strings.Contains(contentType, "multipart/form-data") {
		return errs.NewValidationError(
			"Content-Type must be multipart/form-data for provider creation",
			map[string]any{"contentType": contentType},
		)
	}

	// Check required form fields
	metadataJSON := c.PostForm("metadata")
	if metadataJSON == "" {
		return errs.NewValidationError("metadata is required", nil)
	}

	modelsFileHeader, err := c.FormFile("models")
	if err != nil {
		return errs.NewValidationError("models file is required", map[string]any{"error": err.Error()})
	}

	// Validate models file size and extension
	if validationErr := validation.ValidateUploadedFile(modelsFileHeader, []string{".json"}, constants.MaxModelsFileSize); validationErr != nil {
		return validationErr
	}

	// Validate icon file size and extension (the icon is optional)
	if iconFileHeader, err := c.FormFile("icon"); err == nil {
		if validationErr := validation.ValidateUploadedFile(iconFileHeader, []string{".png", ".svg"}, constants.MaxIconSize); validationErr != nil {
			return validationErr
		}
	}

	return nil
}

// ValidateProviderReleaseRequest validates the request for provider release
// Checks Content-Type for multipart/form-data, required definition and gateway template files
func ValidateProviderReleaseRequest(c *gin.Context) *errs.AppError {
	contentType := c.GetHeader("Content-Type")
	if !strings.Contains(contentType, "multipart/form-data") {
		return errs.NewValidationError(
			"Content-Type must be multipart/form-data for provider release",
			map[string]any{"contentType": contentType},
		)
	}

	definitionFileHeader, err := c.FormFile("definition")
	if err != nil {
		return errs.NewValidationError("definition file is required", map[string]any{"error": err.Error()})
	}

	// Validate definition file size and extension
	if validationErr := validation.ValidateUploadedFile(definitionFileHeader, []string{".yaml", ".yml"}, constants.MaxDefinitionSize); validationErr != nil {
		return validationErr
	}

	gatewayTemplateFileHeader, err := c.FormFile("gatewayTemplate")
	if err != nil {
		return errs.NewValidationError("gateway template file is required", map[string]any{"error": err.Error()})
	}

	// Validate gateway template file size and extension
	if validationErr := validation.ValidateUploadedFile(gatewayTemplateFileHeader, []string{".yaml", ".yml"}, constants.MaxDefinitionSize); validationErr != nil {
		return validationErr
	}

	// Validate platform template file size and extension (the platform template is optional)
	if platformTemplateFileHeader, err := c.FormFile("platformTemplate"); err == nil {
		if validationErr := validation.ValidateUploadedFile(platformTemplateFileHeader, []string{".json"}, constants.MaxDefinitionSize); validationErr != nil {
			return validationErr
		}
	}

	return nil
}
