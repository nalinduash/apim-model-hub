/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package dto

import (
	"time"
)

// BaseResponse is the standard API response envelope
type BaseResponse struct {
	Data interface{} `json:"data"`
	Meta MetaDTO     `json:"meta"`
}

// PaginatedResponse is the API response envelope for paginated results
type PaginatedResponse struct {
	Count      int           `json:"count"`
	Data       interface{}   `json:"data"`
	Pagination PaginationDTO `json:"pagination"`
	Meta       MetaDTO       `json:"meta"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Code        int      `json:"code"`
	Message     string   `json:"message"`
	Description string   `json:"description"`
	MoreInfo    string   `json:"moreInfo"`
	Error       []string `json:"error"`
}

// MetaDTO contains response metadata
type MetaDTO struct {
	TraceID   string    `json:"trace_id"`
	Timestamp time.Time `json:"timestamp"`
	RequestID string    `json:"request_id"`
}

// PaginationDTO contains pagination information
type PaginationDTO struct {
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
	Total  int `json:"total"`
}

// DocsAllResponseDTO contains all documentation pages as an array
type DocsAllResponseDTO []DocsSingleResponseDTO

// DocsSingleResponseDTO represents a single documentation page
type DocsSingleResponseDTO struct {
	Page    string `json:"page"`
	Format  string `json:"format"`
	Content string `json:"content"`
}

// DocsIndexResponseDTO represents the documentation index with storage information
type DocsIndexResponseDTO struct {
	Provider    string        `json:"provider"`
	Version     string        `json:"version"`
	Entry       string        `json:"entry"`
	Navigation  []DocsPageDTO `json:"navigation"`
	StoragePath string        `json:"storagePath,omitempty"` // Storage URL for the provider docs
}

// DocsPageDTO represents a single documentation page or folder in the index
type DocsPageDTO struct {
	Type     string        `json:"type,omitempty"` // "file" or "folder"
	Title    string        `json:"title"`
	Path     string        `json:"path,omitempty"`     // Relative path for files
	Children []DocsPageDTO `json:"children,omitempty"` // For folders
}

// ProviderMetadataDTO represents provider metadata
type ProviderMetadataDTO struct {
	DisplayName string   `json:"displayName" binding:"required"`
	Provider    string   `json:"provider" binding:"required"`
	Description string   `json:"description"`
	Categories  []string `json:"categories"`
}

// SyncResponseDTO represents the sync response payload
type SyncResponseDTO struct {
	ProviderName string `json:"providerName"`
	Version      string `json:"version"`
	Status       string `json:"status"`
}

// HealthResponseDTO represents health check response
type HealthResponseDTO struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

// ResolveProviderRequestDTO represents a resolve provider retrieval request
type ResolveProviderRequestDTO []ResolveProviderItemDTO

// ResolveProviderItemDTO represents a single provider request in the batch
type ResolveProviderItemDTO struct {
	Name              string `json:"name" binding:"required"`
	Version           string `json:"version" binding:"required"`
	VersionResolution string `json:"versionResolution,omitempty"`
}

// ChecksumDTO represents a checksum with algorithm and value
type ChecksumDTO struct {
	Algorithm string `json:"algorithm"`
	Value     string `json:"value"`
}

// ResolveProviderVersionResponse represents a resolved provider version for API responses
type ResolveProviderVersionResponse struct {
	ProviderName string `json:"provider_name"`
	Version      string `json:"version"`
}

// ProviderDTO represents the standardized provider object
// Used across all GET endpoints for consistent response structure
type ProviderDTO struct {
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	DisplayName string   `json:"displayName"`
	Description string   `json:"description,omitempty"`
	Provider    string   `json:"provider"`
	Categories  []string `json:"categories"`
	LogoURL     string   `json:"logoUrl,omitempty"`
	BannerURL   string   `json:"bannerUrl,omitempty"`
	IsLatest    bool     `json:"isLatest"`
}
