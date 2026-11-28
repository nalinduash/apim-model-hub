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

	"github.com/wso2/policyhub/internal/constants"
	"github.com/wso2/policyhub/internal/errs"
	"github.com/wso2/policyhub/internal/validation"
)

// ValidatePolicyCreationRequest validates the request for policy creation
// Checks Content-Type for multipart/form-data and required form fields
func ValidatePolicyCreationRequest(c *gin.Context) *errs.AppError {
	contentType := c.GetHeader("Content-Type")
	if !strings.Contains(contentType, "multipart/form-data") {
		return errs.NewValidationError(
			"Content-Type must be multipart/form-data for policy creation",
			map[string]any{"contentType": contentType},
		)
	}

	// Check required form fields
	metadataJSON := c.PostForm("metadata")
	if metadataJSON == "" {
		return errs.NewValidationError("metadata is required", nil)
	}

	docsFileHeader, err := c.FormFile("docs")
	if err != nil {
		return errs.NewValidationError("docs zip file is required", map[string]any{"error": err.Error()})
	}

	// Validate docs zip file size and extension
	if validationErr := validation.ValidateUploadedFile(docsFileHeader, []string{".zip"}, constants.MaxDocsZipSize); validationErr != nil {
		return validationErr
	}

	return nil
}

// ValidatePolicyReleaseRequest validates the request for policy release
// Checks Content-Type for multipart/form-data and required definition file
func ValidatePolicyReleaseRequest(c *gin.Context) *errs.AppError {
	contentType := c.GetHeader("Content-Type")
	if !strings.Contains(contentType, "multipart/form-data") {
		return errs.NewValidationError(
			"Content-Type must be multipart/form-data for policy release",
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

	return nil
}
