/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package provider

import (
	"encoding/json"
	"time"
)

// ProviderMinorVersion represents a minor version with shared metadata
type ProviderMinorVersion struct {
	ID           int32
	ProviderName string
	Version      string
	IsLatest     bool

	// Provider fields (metadata shared across patch versions)
	DisplayName      string
	Provider         string
	Description      *string
	Hosting          string
	OutboundTemplate string
	Icon             []byte
	HasIcon          bool

	// Connection details and certification (auth and links are passed through as published)
	DefaultURL         *string
	Auth               json.RawMessage
	Links              json.RawMessage
	CertificationLevel *string
	CertificationSince *string

	// Models and metadata checksums
	ModelsChecksum   *string
	MetadataChecksum *string

	CreatedAt time.Time
	UpdatedAt time.Time
}

// ProviderPatchVersion represents a patch version with patch-specific data
type ProviderPatchVersion struct {
	ID           int32
	ProviderName string
	Version      string

	DefinitionYAML string

	// Templates generated from the definition
	GatewayTemplateYAML string
	PlatformTemplate    json.RawMessage

	ReleaseDate *time.Time

	MajorVersion       *int32
	MinorVersion       *int32
	PatchVersion       *int32
	MinorVersionString *string

	CreatedAt time.Time
	UpdatedAt time.Time
}

// ProviderVersion represents a provider version (minor version data for non-resolution queries)
type ProviderVersion struct {
	ID           int32
	ProviderName string
	Version      string
	IsLatest     bool

	// Provider fields (metadata shared across patch versions)
	DisplayName      string
	Provider         string
	Description      *string
	Hosting          string
	OutboundTemplate string
	HasIcon          bool
	ModelCount       int

	// Connection details and certification (auth and links are passed through as published)
	DefaultURL         *string
	Auth               json.RawMessage
	Links              json.RawMessage
	CertificationLevel *string
	CertificationSince *string

	// Models and metadata checksums
	ModelsChecksum   *string
	MetadataChecksum *string

	// For API compatibility - definition is fetched from latest patch version
	DefinitionYAML string `json:"definition_yaml,omitempty"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

// ProviderModel represents a model of a provider version
type ProviderModel struct {
	ID                     int32
	ProviderMinorVersionID int32
	Name                   string
	Status                 string
	Source                 *string
	CheckedOn              *string
	DeprecationDate        *string
	Successor              *string
	Pricing                map[string]any // The gateway's model_prices.json entry, as published
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

// ProviderFilters holds filter criteria for listing providers
type ProviderFilters struct {
	Search            string
	HostingTypes      []string
	OutboundTemplates []string
	Offset            int
	Limit             int
}

// PaginationInfo holds pagination metadata
type PaginationInfo struct {
	Offset     int
	Limit      int
	TotalItems int
	TotalPages int
}

// CalculateTotalPages calculates total pages from total items and page size
func CalculateTotalPages(totalItems, pageSize int) int {
	if pageSize == 0 {
		return 0
	}
	pages := totalItems / pageSize
	if totalItems%pageSize > 0 {
		pages++
	}
	return pages
}

// ProviderResolveRequest represents a provider resolution request
type ProviderResolveRequest struct {
	Name              string
	Version           string
	VersionResolution string
}

// ProviderResolveItem represents a provider item in resolve response
type ProviderResolveItem struct {
	Name    string
	Version string
}

// ResolveProviderVersion represents a resolved provider version from database
type ResolveProviderVersion struct {
	ProviderName string `json:"provider_name"`
	Version      string `json:"version"`
}

// Bulk request types for optimization
type ExactVersionRequest struct {
	Name    string
	Version string
}

type PatchVersionRequest struct {
	Name         string
	MajorVersion int32
	MinorVersion int32
}

type MinorVersionRequest struct {
	Name         string
	MajorVersion int32
}

// ProviderMetadata represents the metadata.json structure
type ProviderMetadata struct {
	DisplayName      string `json:"displayName"`
	Provider         string `json:"provider"`
	Description      string `json:"description"`
	Hosting          string `json:"hosting"`
	OutboundTemplate string `json:"outboundTemplate"`
}
