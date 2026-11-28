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
	DocsZip      FileData
	RequestID    string // for temp blob naming
}

// DocumentationCreationRequest represents a domain-level documentation request
type DocumentationCreationRequest struct {
	ProviderName  string
	Version       string              // minor version (x.x)
	Documentation map[string]FileData // key: doc type
	Assets        map[string]FileData // key: asset path
}

// ProviderMetadataRequest represents metadata for provider creation
type ProviderMetadataRequest struct {
	Name        string   `json:"name"`
	DisplayName string   `json:"displayName"`
	Provider    string   `json:"provider"`
	Description string   `json:"description"`
	Categories  []string `json:"categories"`
	LogoPath    string   `json:"logoPath"`
	BannerPath  string   `json:"bannerPath"`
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

	// Validate docs zip file
	if err := r.validateDocsZipFile(); err != nil {
		return err
	}

	return nil
}

// validateDocsZipFile validates the docs zip file
func (r *ProviderCreationRequest) validateDocsZipFile() *errs.AppError {
	if r.DocsZip.Filename == "" {
		return errs.NewValidationError("docs zip file is required", nil)
	}
	if r.DocsZip.Content == "" {
		return errs.NewValidationError("docs zip file content cannot be empty", nil)
	}
	return nil
}
