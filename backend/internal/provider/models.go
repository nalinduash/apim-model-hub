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
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/wso2/modelhub/internal/errs"
)

// DocsIndex represents the navigation structure for documentation
type DocsIndex struct {
	Provider   string     `json:"provider"`
	Version    string     `json:"version"`
	Entry      string     `json:"entry"`
	Navigation []DocsPage `json:"navigation"`
}

// DocsPage represents a single documentation page or folder
type DocsPage struct {
	Type     string     `json:"type,omitempty"` // "file" or "folder"
	Title    string     `json:"title"`
	Path     string     `json:"path,omitempty"`     // For files
	Children []DocsPage `json:"children,omitempty"` // For folders
}

// ProviderMinorVersion represents a minor version with shared metadata
type ProviderMinorVersion struct {
	ID           int32
	ProviderName string
	Version      string
	IsLatest     bool

	// Provider fields (metadata shared across patch versions)
	DisplayName string
	Provider    string
	Description *string
	Categories  StringArray
	LogoPath    *string
	BannerPath  *string

	// Documentation checksums and index
	DocsChecksum     *string
	MetadataChecksum *string
	DocsIndex        *DocsIndex
	DocVersion       int32

	CreatedAt time.Time
	UpdatedAt time.Time
}

// ProviderPatchVersion represents a patch version with patch-specific data
type ProviderPatchVersion struct {
	ID           int32
	ProviderName string
	Version      string

	DefinitionYAML string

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
	DisplayName string
	Provider    string
	Description *string
	Categories  StringArray
	LogoPath    *string
	BannerPath  *string

	// Documentation checksums and index
	DocsChecksum     *string
	MetadataChecksum *string
	DocVersion       int32

	// For API compatibility - definition is fetched from latest patch version
	DefinitionYAML string `json:"definition_yaml,omitempty"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

// ProviderDoc represents a documentation page
type ProviderDoc struct {
	ID                     int32
	ProviderMinorVersionID int32
	Page                   string
	ContentURL             string
	ExtractedText          *string // Plain text extracted from markdown for search
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

// StringArray is a custom type for JSONB string arrays
type StringArray []string

// Scan implements the sql.Scanner interface
func (s *StringArray) Scan(value interface{}) error {
	if value == nil {
		*s = []string{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		*s = []string{}
		return nil
	}

	return json.Unmarshal(bytes, s)
}

// Value implements the driver.Valuer interface
func (s StringArray) Value() (driver.Value, error) {
	if len(s) == 0 {
		return json.Marshal([]string{})
	}
	return json.Marshal(s)
}

// Scan implements the sql.Scanner interface for DocsIndex
func (d *DocsIndex) Scan(value interface{}) error {
	if value == nil {
		*d = DocsIndex{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		*d = DocsIndex{}
		return nil
	}

	if err := json.Unmarshal(bytes, d); err != nil {
		return errs.NewValidationError("failed to unmarshal docs_index", map[string]any{"error": err.Error()})
	}

	// Validate schema after unmarshal
	if err := d.Validate(); err != nil {
		return err
	}

	return nil
}

// Validate checks if DocsIndex has required fields and valid structure
func (d *DocsIndex) Validate() *errs.AppError {
	if d.Provider == "" {
		return errs.NewValidationError("docs_index.provider is required", nil)
	}
	if d.Version == "" {
		return errs.NewValidationError("docs_index.version is required", nil)
	}
	// Entry can be empty if there are no docs
	// Navigation can be nil (treated as empty)
	if d.Navigation != nil {
		// Validate navigation structure
		for i, page := range d.Navigation {
			if err := validateDocsPage(page, fmt.Sprintf("navigation[%d]", i)); err != nil {
				return err
			}
		}
	}

	return nil
}

// validateDocsPage recursively validates a DocsPage and its children
func validateDocsPage(page DocsPage, path string) *errs.AppError {
	if page.Title == "" {
		return errs.NewValidationError("title is required", map[string]any{"path": path})
	}

	// Type should be "file" or "folder" if specified
	if page.Type != "" && page.Type != "file" && page.Type != "folder" {
		return errs.NewValidationError("type must be 'file' or 'folder'", map[string]any{
			"path": path,
			"type": page.Type,
		})
	}

	// If type is file, path should be specified
	if page.Type == "file" && page.Path == "" {
		return errs.NewValidationError("path is required for file type", map[string]any{"path": path})
	}

	// If type is folder, should have children
	if page.Type == "folder" && len(page.Children) == 0 {
		return errs.NewValidationError("children is required for folder type", map[string]any{"path": path})
	}

	// Validate children recursively
	for i, child := range page.Children {
		if err := validateDocsPage(child, fmt.Sprintf("%s.children[%d]", path, i)); err != nil {
			return err
		}
	}

	return nil
}

// Value implements the driver.Valuer interface for DocsIndex
func (d DocsIndex) Value() (driver.Value, error) {
	return json.Marshal(d)
}

// ProviderFilters holds filter criteria for listing providers
type ProviderFilters struct {
	Search     string
	Categories []string
	Providers  []string
	Offset     int
	Limit      int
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
	DisplayName string   `json:"displayName"`
	Provider    string   `json:"provider"`
	Description string   `json:"description"`
	Categories  []string `json:"categories"`
}
