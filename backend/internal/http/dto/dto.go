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
	"encoding/json"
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

// ProviderMetadataDTO represents provider metadata
type ProviderMetadataDTO struct {
	DisplayName      string `json:"displayName" binding:"required"`
	Provider         string `json:"provider" binding:"required"`
	Description      string `json:"description"`
	Hosting          string `json:"hosting" binding:"required"`
	OutboundTemplate string `json:"outboundTemplate" binding:"required"`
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
	Name             string            `json:"name"`
	Version          string            `json:"version"`
	DisplayName      string            `json:"displayName"`
	Description      string            `json:"description,omitempty"`
	Provider         string            `json:"provider"`
	Hosting          string            `json:"hosting"`
	OutboundTemplate string            `json:"outboundTemplate"`
	DefaultURL       string            `json:"defaultUrl,omitempty"`
	Auth             json.RawMessage   `json:"auth,omitempty"`
	Links            json.RawMessage   `json:"links,omitempty"`
	Certification    *CertificationDTO `json:"certification,omitempty"`
	ModelCount       int               `json:"modelCount"`
	IconURL          string            `json:"iconUrl,omitempty"` // Relative to the API's base URL
	IsLatest         bool              `json:"isLatest"`
}

// CertificationDTO represents the certification level a provider version holds
type CertificationDTO struct {
	Level string `json:"level"`
	Since string `json:"since,omitempty"`
}

// ModelDTO represents the standardized model object
// Used across all model GET endpoints for consistent response structure
type ModelDTO struct {
	Provider        string         `json:"provider"`
	Name            string         `json:"name"`
	Status          string         `json:"status"`
	Source          string         `json:"source,omitempty"`
	CheckedOn       string         `json:"checkedOn,omitempty"`
	DeprecationDate string         `json:"deprecationDate,omitempty"`
	Successor       string         `json:"successor,omitempty"`
	Pricing         map[string]any `json:"pricing"` // The gateway's model_prices.json entry, as published
}
