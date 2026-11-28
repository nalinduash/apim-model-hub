/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package errs

import (
	"net/http"
)

// Code represents a machine-readable error code
type Code string

const (
	CodeProviderVersionNotFound    Code = "PROVIDER_VERSION_NOT_FOUND"
	CodeProviderDefinitionNotFound Code = "PROVIDER_DEFINITION_NOT_FOUND"
	CodeProviderIconNotFound       Code = "PROVIDER_ICON_NOT_FOUND"
	CodeProviderTemplateNotFound   Code = "PROVIDER_TEMPLATE_NOT_FOUND"
	CodeModelNotFound              Code = "MODEL_NOT_FOUND"
	CodeValidationError            Code = "VALIDATION_ERROR"
	CodeConflictError              Code = "CONFLICT_ERROR"
	CodeSyncFetchFailed            Code = "SYNC_FETCH_FAILED"
	CodeInternalServerError        Code = "INTERNAL_SERVER_ERROR"
	CodeDatabaseError              Code = "DB_ERROR"
	CodeUploadFailed               Code = "UPLOAD_FAILED"
)

// AppError represents a structured application error
type AppError struct {
	Code       Code           `json:"code"`
	HTTPStatus int            `json:"-"`
	Message    string         `json:"message"`
	Details    map[string]any `json:"details,omitempty"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	return string(e.Code) + ": " + e.Message
}

// NewValidationError creates a validation error
func NewValidationError(msg string, details map[string]any) *AppError {
	return &AppError{
		Code:       CodeValidationError,
		HTTPStatus: http.StatusBadRequest,
		Message:    msg,
		Details:    details,
	}
}

// NewNotFoundError creates a not found error
func NewNotFoundError(code Code, msg string, details map[string]any) *AppError {
	return &AppError{
		Code:       code,
		HTTPStatus: http.StatusNotFound,
		Message:    msg,
		Details:    details,
	}
}

// NewConflictError creates a conflict error
func NewConflictError(code Code, msg string, details map[string]any) *AppError {
	return &AppError{
		Code:       code,
		HTTPStatus: http.StatusConflict,
		Message:    msg,
		Details:    details,
	}
}

// NewInternalError creates an internal server error
func NewInternalError(msg string, details map[string]any) *AppError {
	return &AppError{
		Code:       CodeInternalServerError,
		HTTPStatus: http.StatusInternalServerError,
		Message:    msg,
		Details:    details,
	}
}

// NewDatabaseError creates a database error
func NewDatabaseError(msg string, details map[string]any) *AppError {
	return &AppError{
		Code:       CodeDatabaseError,
		HTTPStatus: http.StatusInternalServerError,
		Message:    msg,
		Details:    details,
	}
}

// SanitizeDatabaseError creates a user-friendly database error without internal details
func SanitizeDatabaseError(operation string) *AppError {
	return &AppError{
		Code:       CodeDatabaseError,
		HTTPStatus: http.StatusInternalServerError,
		Message:    "A database error occurred while processing your request",
		Details:    map[string]any{"operation": operation},
	}
}

// ProviderVersionNotFound creates a provider version not found error
func ProviderVersionNotFound(name, version string) *AppError {
	return NewNotFoundError(
		CodeProviderVersionNotFound,
		"Provider version not found",
		map[string]any{
			"providerName": name,
			"version":      version,
		},
	)
}

// ProviderDefinitionNotFound creates a provider definition not found error
func ProviderDefinitionNotFound(name, version string) *AppError {
	return NewNotFoundError(
		CodeProviderDefinitionNotFound,
		"Provider definition not found",
		map[string]any{
			"providerName": name,
			"version":      version,
		},
	)
}

// ProviderTemplateNotFound creates a provider template not found error
func ProviderTemplateNotFound(name, version string) *AppError {
	return NewNotFoundError(
		CodeProviderTemplateNotFound,
		"Provider template not found",
		map[string]any{
			"providerName": name,
			"version":      version,
		},
	)
}

// ModelNotFound creates a model not found error
func ModelNotFound(providerName, name string) *AppError {
	return NewNotFoundError(
		CodeModelNotFound,
		"Model not found",
		map[string]any{
			"providerName": providerName,
			"model":        name,
		},
	)
}
