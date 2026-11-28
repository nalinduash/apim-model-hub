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
	"encoding/json"

	"github.com/wso2/modelhub/internal/constants"
	"github.com/wso2/modelhub/internal/errs"
	"github.com/wso2/modelhub/internal/provider"
)

// Domain models that do not depend on HTTP transport layer

// FileData represents file content and metadata independent of HTTP
type FileData struct {
	Filename string
	Content  string
	Size     int64
}

// ProviderCreationRequest represents a domain-level provider creation request
type ProviderCreationRequest struct {
	ProviderName string
	Version      string // minor version (x.x)
	Metadata     ProviderMetadataRequest
	ModelsFile   FileData
	IconFile     *FileData // optional; nil keeps the stored icon
	RequestID    string    // for request tracing
}

// ProviderMetadataRequest represents metadata for provider creation
type ProviderMetadataRequest struct {
	Name             string               `json:"name"`
	DisplayName      string               `json:"displayName"`
	Provider         string               `json:"provider"`
	Description      string               `json:"description"`
	Hosting          string               `json:"hosting"`
	OutboundTemplate string               `json:"outboundTemplate"`
	DefaultURL       string               `json:"defaultUrl"`
	Auth             json.RawMessage      `json:"auth"`  // Passed through as published
	Links            json.RawMessage      `json:"links"` // Passed through as published
	Certification    CertificationRequest `json:"certification"`
}

// CertificationRequest represents the certification level a provider version holds
type CertificationRequest struct {
	Level string `json:"level"`
	Since string `json:"since"`
}

// ProviderModelRequest represents one model in models.json
type ProviderModelRequest struct {
	Name            string         `json:"name"`
	Status          string         `json:"status"`
	Source          string         `json:"source"`
	CheckedOn       string         `json:"checkedOn"`
	DeprecationDate string         `json:"deprecationDate"`
	Successor       string         `json:"successor"`
	Pricing         map[string]any `json:"pricing"` // The gateway's model_prices.json entry
}

// ModelListKind is the kind of the models.json document gateway-controllers publishes
const ModelListKind = "ModelList"

// ModelListRequest represents models.json as gateway-controllers writes it: a
// ModelList document naming its provider
type ModelListRequest struct {
	Kind     string                 `json:"kind"`
	Provider string                 `json:"provider"`
	Models   []ProviderModelRequest `json:"models"`
}

// SyncResult represents the result of a sync operation
type SyncResult struct {
	ProviderName string
	Version      string
	Status       string
}

// Validate validates the provider creation request
func (r *ProviderCreationRequest) Validate() *errs.AppError {
	// Validate that metadata.name matches URL parameter
	if r.Metadata.Name != r.ProviderName {
		return errs.NewValidationError("metadata.name must match URL parameter", map[string]any{
			"url_name":      r.ProviderName,
			"metadata_name": r.Metadata.Name,
		})
	}

	// Validate provider name format
	if err := provider.ValidateProviderName(r.ProviderName); err != nil {
		return err
	}

	// Validate version format (minor version x.x)
	if err := provider.ValidateMinorVersion(r.Version); err != nil {
		return err
	}

	// Validate metadata fields
	if err := provider.ValidateDisplayName(r.Metadata.DisplayName); err != nil {
		return err
	}
	if err := provider.ValidateProvider(r.Metadata.Provider); err != nil {
		return err
	}
	if err := provider.ValidateDescription(r.Metadata.Description); err != nil {
		return err
	}
	if err := provider.ValidateHosting(r.Metadata.Hosting); err != nil {
		return err
	}
	if err := provider.ValidateOutboundTemplate(r.Metadata.OutboundTemplate); err != nil {
		return err
	}
	if len(r.Metadata.DefaultURL) > constants.MaxDefaultURLLength {
		return errs.NewValidationError("default URL too long", map[string]any{
			"maxLength": constants.MaxDefaultURLLength,
		})
	}

	// Validate models file
	if err := r.validateModelsFile(); err != nil {
		return err
	}

	return nil
}

// validateModelsFile validates the models file
func (r *ProviderCreationRequest) validateModelsFile() *errs.AppError {
	if r.ModelsFile.Filename == "" {
		return errs.NewValidationError("models file is required", nil)
	}
	if r.ModelsFile.Content == "" {
		return errs.NewValidationError("models file content cannot be empty", nil)
	}
	return nil
}

// Validate validates a model of models.json
func (m *ProviderModelRequest) Validate() *errs.AppError {
	if err := provider.ValidateModelName(m.Name); err != nil {
		return err
	}
	if err := provider.ValidateModelStatus(m.Status); err != nil {
		return err
	}
	if m.Pricing == nil {
		return errs.NewValidationError("model pricing is required", map[string]any{
			"model": m.Name,
		})
	}
	return nil
}
