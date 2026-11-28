/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package handlers

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/wso2/modelhub/internal/constants"
	"github.com/wso2/modelhub/internal/http/dto"
	"github.com/wso2/modelhub/internal/http/middleware"
	"github.com/wso2/modelhub/internal/logging"
	"github.com/wso2/modelhub/internal/provider"
)

// ProviderHandler handles provider-related HTTP requests
type ProviderHandler struct {
	service *provider.Service
	logger  *logging.Logger
}

// NewProviderHandler creates a new provider handler
func NewProviderHandler(service *provider.Service, logger *logging.Logger) *ProviderHandler {
	return &ProviderHandler{
		service: service,
		logger:  logger,
	}
}

// ListProviders handles GET /providers
func (h *ProviderHandler) ListProviders(c *gin.Context) {
	h.logger.Info("List providers request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path))

	filters := provider.ProviderFilters{
		Search:     c.Query("search"),
		Categories: parseCommaSeparatedValues(c, "category", "categories"),
		Providers:  parseCommaSeparatedValues(c, "provider", "providers"),
		Offset:     getIntQuery(c, "offset", 0),
		Limit:      getIntQuery(c, "limit", constants.DefaultPageSize),
	}

	providers, pagination, err := h.service.ListProviders(c.Request.Context(), filters)
	if err != nil {
		h.logger.Error("Failed to list providers",
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	// Convert to DTOs
	items := make([]dto.ProviderDTO, 0, len(providers))
	for _, p := range providers {
		items = append(items, h.toProviderDTO(p))
	}

	paginationDTO := dto.PaginationDTO{
		Offset: filters.Offset,
		Limit:  filters.Limit,
		Total:  pagination.TotalItems,
	}

	h.logger.Info("List providers completed successfully",
		zap.Int("count", len(items)),
		zap.Int("total", pagination.TotalItems))

	middleware.SendSuccessWithPagination(c, items, len(items), paginationDTO)
}

// GetProviderSummary handles GET /providers/{name}
func (h *ProviderHandler) GetProviderSummary(c *gin.Context) {
	name := c.Param("name")

	h.logger.Info("Get provider summary request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("provider_name", name))

	providerVersion, err := h.service.GetProviderWithLatestVersion(c.Request.Context(), name)
	if err != nil {
		h.logger.Error("Failed to get provider summary",
			zap.String("provider_name", name),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	providerData := h.toProviderDTO(providerVersion)

	h.logger.Info("Get provider summary completed successfully",
		zap.String("provider_name", name))

	middleware.SendSuccess(c, providerData)
}

// ListProviderVersions handles GET /providers/{name}/versions
func (h *ProviderHandler) ListProviderVersions(c *gin.Context) {
	name := c.Param("name")
	offset := getIntQuery(c, "offset", 0)
	limit := getIntQuery(c, "limit", constants.DefaultPageSize)

	h.logger.Info("List provider versions request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("provider_name", name),
		zap.Int("offset", offset),
		zap.Int("limit", limit))

	versions, pagination, err := h.service.ListProviderVersions(c.Request.Context(), name, offset, limit)
	if err != nil {
		h.logger.Error("Failed to list provider versions",
			zap.String("provider_name", name),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	// Convert to DTOs
	items := make([]dto.ProviderDTO, 0, len(versions))
	for _, v := range versions {
		items = append(items, h.toProviderDTO(v))
	}

	paginationDTO := dto.PaginationDTO{
		Offset: offset,
		Limit:  limit,
		Total:  pagination.TotalItems,
	}

	h.logger.Info("List provider versions completed successfully",
		zap.String("provider_name", name),
		zap.Int("count", len(items)),
		zap.Int("total", pagination.TotalItems))

	middleware.SendSuccessWithPagination(c, items, len(items), paginationDTO)
}

// GetProviderVersionDetail handles GET /providers/{name}/versions/{version}
func (h *ProviderHandler) GetProviderVersionDetail(c *gin.Context) {
	name := c.Param("name")
	version := c.Param("version")

	h.logger.Info("Get provider version detail request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("provider_name", name),
		zap.String("version", version))

	// Get version detail
	providerVersion, err := h.service.GetProviderVersion(c.Request.Context(), name, version)
	if err != nil {
		h.logger.Error("Failed to get provider version detail",
			zap.String("provider_name", name),
			zap.String("version", version),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	providerData := h.toProviderDTO(providerVersion)

	h.logger.Info("Get provider version detail completed successfully",
		zap.String("provider_name", name),
		zap.String("version", version))

	middleware.SendSuccess(c, providerData)
}

// GetProviderDefinition handles GET /providers/{name}/versions/{version}/definition
func (h *ProviderHandler) GetProviderDefinition(c *gin.Context) {
	name := c.Param("name")
	version := c.Param("version")

	h.logger.Info("Get provider definition request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("provider_name", name),
		zap.String("version", version))

	definition, err := h.service.GetProviderDefinition(c.Request.Context(), name, version)
	if err != nil {
		h.logger.Error("Failed to get provider definition",
			zap.String("provider_name", name),
			zap.String("version", version),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	h.logger.Info("Get provider definition completed successfully",
		zap.String("provider_name", name),
		zap.String("version", version))

	// Return raw YAML without envelope
	c.Data(constants.HTTPStatusOK, "text/yaml", definition)
}

// GetAllDocs handles GET /providers/{name}/versions/{version}/docs
// Returns the documentation index with relative storage paths
func (h *ProviderHandler) GetDocs(c *gin.Context) {
	name := c.Param("name")
	version := c.Param("version")

	h.logger.Info("Get documentation index request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("provider_name", name),
		zap.String("version", version))

	docsIndexInfo, err := h.service.GetDocsIndex(c.Request.Context(), name, version)
	if err != nil {
		h.logger.Error("Failed to get documentation index",
			zap.String("provider_name", name),
			zap.String("version", version),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	response := toDocsIndexResponseDTO(docsIndexInfo)

	h.logger.Info("Get documentation index completed successfully",
		zap.String("provider_name", name),
		zap.String("version", version),
		zap.Bool("has_index", docsIndexInfo.DocsIndex != nil))

	middleware.SendSuccess(c, response)
}

// GetCategories handles GET /providers/categories
func (h *ProviderHandler) GetCategories(c *gin.Context) {
	h.logger.Info("Get categories request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path))

	categories, err := h.service.GetDistinctCategories(c.Request.Context())
	if err != nil {
		h.logger.Error("Failed to get categories",
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	h.logger.Info("Get categories completed successfully",
		zap.Int("count", len(categories)))

	middleware.SendSuccess(c, categories)
}

// GetProviders handles GET /providers/providers
func (h *ProviderHandler) GetProviders(c *gin.Context) {
	h.logger.Info("Get providers request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path))

	providers, err := h.service.GetDistinctProviders(c.Request.Context())
	if err != nil {
		h.logger.Error("Failed to get providers",
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	h.logger.Info("Get providers completed successfully",
		zap.Int("count", len(providers)))

	middleware.SendSuccess(c, providers)
}

// ResolveProviders handles POST /providers/resolve
func (h *ProviderHandler) ResolveProviders(c *gin.Context) {
	h.logger.Info("Resolve providers request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path))

	var req dto.ResolveProviderRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Failed to bind resolve providers request",
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	// Prepare requests
	requests := make([]*provider.ProviderResolveRequest, 0, len(req))
	for _, item := range req {
		normalizedVersion := provider.NormalizeVersion(item.Version)

		// Default versionResolution to "minor" if not provided
		versionResolution := item.VersionResolution
		if versionResolution == "" {
			versionResolution = provider.VersionResolutionMinor
		}

		requests = append(requests, &provider.ProviderResolveRequest{
			Name:              item.Name,
			Version:           normalizedVersion,
			VersionResolution: versionResolution,
		})
	}

	// Resolve providers
	resolved, err := h.service.ResolveProviderVersions(c.Request.Context(), requests)
	if err != nil {
		h.logger.Error("Failed to resolve provider versions",
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	// Convert to response DTO
	response := make([]dto.ResolveProviderVersionResponse, 0, len(resolved))
	for _, item := range resolved {
		response = append(response, dto.ResolveProviderVersionResponse{
			ProviderName: item.Name,
			Version:      item.Version,
		})
	}

	h.logger.Info("Resolve providers completed successfully",
		zap.Int("requested_count", len(requests)),
		zap.Int("resolved_count", len(response)))

	middleware.SendSuccess(c, response)
}

// Helper functions

func getIntQuery(c *gin.Context, key string, defaultValue int) int {
	valueStr := c.Query(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

// toProviderDTO converts provider version to standardized DTO
func (h *ProviderHandler) toProviderDTO(v *provider.ProviderVersion) dto.ProviderDTO {
	desc := ""
	if v.Description != nil {
		desc = *v.Description
	}

	logoURL := ""
	if v.LogoPath != nil {
		if generated := h.service.GenerateAssetURL(v, v.LogoPath); generated != nil {
			logoURL = *generated
		}
	}

	bannerURL := ""
	if v.BannerPath != nil {
		if generated := h.service.GenerateAssetURL(v, v.BannerPath); generated != nil {
			bannerURL = *generated
		}
	}

	return dto.ProviderDTO{
		Name:        v.ProviderName,
		Version:     v.Version,
		DisplayName: v.DisplayName,
		Description: desc,
		Provider:    v.Provider,
		Categories:  v.Categories,
		LogoURL:     logoURL,
		BannerURL:   bannerURL,
		IsLatest:    v.IsLatest,
	}
}

// toDocsIndexResponseDTO converts service DocsIndexInfo to DTO
func toDocsIndexResponseDTO(info *provider.DocsIndexInfo) dto.DocsIndexResponseDTO {
	if info == nil || info.DocsIndex == nil {
		return dto.DocsIndexResponseDTO{}
	}

	response := dto.DocsIndexResponseDTO{
		Provider:    info.DocsIndex.Provider,
		Version:     info.DocsIndex.Version,
		Entry:       info.DocsIndex.Entry,
		Navigation:  convertDocsPages(info.DocsIndex.Navigation),
		StoragePath: info.StoragePath,
	}

	return response
}

// convertDocsPages recursively converts DocsPage slices from domain to DTO with depth limit
func convertDocsPages(pages []provider.DocsPage) []dto.DocsPageDTO {
	return convertDocsPagesWithDepth(pages, 0, constants.MaxNavigationDepth)
}

// convertDocsPagesWithDepth recursively converts DocsPage slices with depth protection
func convertDocsPagesWithDepth(pages []provider.DocsPage, currentDepth int, maxDepth int) []dto.DocsPageDTO {
	if len(pages) == 0 {
		return nil
	}

	if currentDepth >= maxDepth {
		// Prevent excessive recursion, treat remaining as files without children
		result := make([]dto.DocsPageDTO, 0, len(pages))
		for _, page := range pages {
			pageDTO := dto.DocsPageDTO{
				Type:  page.Type,
				Title: page.Title,
				Path:  page.Path,
				// Children omitted to prevent deep recursion
			}
			result = append(result, pageDTO)
		}
		return result
	}

	result := make([]dto.DocsPageDTO, 0, len(pages))
	for _, page := range pages {
		pageDTO := dto.DocsPageDTO{
			Type:  page.Type,
			Title: page.Title,
			Path:  page.Path,
		}

		// Recursively convert children with depth check
		if len(page.Children) > 0 {
			pageDTO.Children = convertDocsPagesWithDepth(page.Children, currentDepth+1, maxDepth)
		}

		result = append(result, pageDTO)
	}

	return result
}

// parseCommaSeparatedValues parses comma-separated values from query parameters
// Supports both singular and plural parameter names for backward compatibility
func parseCommaSeparatedValues(c *gin.Context, singularParam, pluralParam string) []string {
	// Try singular form first, then plural
	value := c.Query(singularParam)
	if value == "" {
		value = c.Query(pluralParam)
	}

	if value == "" {
		return nil
	}

	// Split by comma and trim whitespace
	values := strings.Split(value, ",")
	var result []string
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v != "" {
			result = append(result, v)
		}
	}

	return result
}
