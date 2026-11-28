/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package url

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/wso2/modelhub/internal/config"
)

// Service is responsible ONLY for Azure Blob URL and path generation
type Service struct {
	accountName    string
	container      string
	baseURL        string
	docsBasePrefix string
}

// docsBasePrefix is the constant prefix for provider docs paths
// const docsBasePrefix = "provider-docs"

// NewService creates a new URL service with precomputed base URL
// Base URL format: https://{account}.blob.core.windows.net/{container}
func NewService(cfg *config.StorageConfig) *Service {
	baseURL := fmt.Sprintf(
		"https://%s.blob.core.windows.net/%s",
		cfg.AccountName,
		cfg.ContainerName,
	)

	return &Service{
		accountName:    cfg.AccountName,
		container:      cfg.ContainerName,
		baseURL:        baseURL,
		docsBasePrefix: cfg.BasePath,
	}
}

// join safely joins path segments without duplicate slashes
func join(parts ...string) string {
	clean := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			clean = append(clean, strings.Trim(p, "/"))
		}
	}
	return strings.Join(clean, "/")
}

// baseDocsPath generates the base path for provider docs without version
// Format: provider-docs/{providerName}/{version}
func (s *Service) baseDocsPath(providerName, version string) string {
	return join(s.docsBasePrefix, providerName, version)
}

// docsBasePathWithVersion generates the base path for docs with version
// Format: provider-docs/{providerName}/{version}/v{docVersion}
func (s *Service) docsBasePathWithVersion(providerName, version string, docVersion int32) string {
	return join(
		s.baseDocsPath(providerName, version),
		fmt.Sprintf("v%d", docVersion),
	)
}

// blobURL generates a full Azure Blob URL from a relative path
func (s *Service) blobURL(path string) string {
	if path == "" {
		return ""
	}
	return s.baseURL + "/" + strings.TrimLeft(path, "/")
}

/*
|--------------------------------------------------------------------------
| Azure Service URLs
|--------------------------------------------------------------------------
*/

// GenerateServiceURL returns the Azure Blob service URL (no container path)
func (s *Service) GenerateServiceURL() string {
	return fmt.Sprintf("https://%s.blob.core.windows.net/", s.accountName)
}

/*
|--------------------------------------------------------------------------
| Provider Docs Paths (relative)
|--------------------------------------------------------------------------
*/

// GenerateDocsBasePath
// Format: provider-docs/{providerName}/{version}
func (s *Service) GenerateDocsBasePath(providerName, version string) string {
	return s.baseDocsPath(providerName, version)
}

// GenerateDocsPathWithVersion
// Format: provider-docs/{providerName}/{version}/v{docVersion}/
func (s *Service) GenerateDocsPathWithVersion(
	providerName, version string,
	docVersion int32,
) string {
	return s.docsBasePathWithVersion(providerName, version, docVersion) + "/"
}

/*
|--------------------------------------------------------------------------
| Provider Docs URLs (absolute)
|--------------------------------------------------------------------------
*/

// GenerateDocsStoragePath
// Format:
// https://{account}.blob.core.windows.net/{container}/provider-docs/{name}/{version}/v{docVersion}
func (s *Service) GenerateDocsStoragePath(
	providerName, version string,
	docVersion int32,
) string {
	path := s.docsBasePathWithVersion(providerName, version, docVersion)
	return s.blobURL(path)
}

// GenerateAssetURL generates the full asset URL for a provider asset
func (s *Service) GenerateAssetURL(
	providerName, version string,
	docVersion int32,
	relativePath string,
) string {
	if relativePath == "" {
		return ""
	}

	path := join(
		s.docsBasePathWithVersion(providerName, version, docVersion),
		relativePath,
	)

	return s.blobURL(path)
}

/*
|--------------------------------------------------------------------------
| Temporary Storage Paths
|--------------------------------------------------------------------------
*/

// GenerateTempBlobPrefix
// Format: temp/{requestID}/{providerName}/{version}/
func (s *Service) GenerateTempBlobPrefix(
	requestID, providerName, version string,
) string {
	return join("temp", requestID, providerName, version) + "/"
}

// GenerateRequestTempDir generates just the request-level temp directory
// Format: temp/{requestID}
func (s *Service) GenerateRequestTempDir(requestID string) string {
	return join("temp", requestID)
}

/*
|--------------------------------------------------------------------------
| Temporary Workspace Paths
|--------------------------------------------------------------------------
*/
// GenerateWorkspacePath generates the local workspace path for processing
// Format: /tmp/modelhub/{providerName}/{version}/{requestID}
func (s *Service) GenerateWorkspacePath(
	providerName, version, requestID string,
) string {
	return fmt.Sprintf("/tmp/modelhub/%s/%s/%s", providerName, version, requestID)
}

/*
|--------------------------------------------------------------------------
| Version Parsing Utilities
|--------------------------------------------------------------------------
*/

// ParseDocVersionNumber extracts the numeric part from a doc version string (e.g., "v3" -> 3)
// This centralizes version parsing logic for consistency across the application
func (s *Service) ParseDocVersionNumber(docVersion string) (int32, error) {
	if !strings.HasPrefix(docVersion, "v") {
		return 0, fmt.Errorf("invalid doc version format: %s", docVersion)
	}

	numStr := strings.TrimPrefix(docVersion, "v")
	num, err := strconv.ParseInt(numStr, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("failed to parse doc version number: %w", err)
	}

	return int32(num), nil
}
