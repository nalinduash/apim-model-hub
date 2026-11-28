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

	"github.com/wso2/policyhub/internal/constants"
	"github.com/wso2/policyhub/internal/http/dto"
	"github.com/wso2/policyhub/internal/http/middleware"
	"github.com/wso2/policyhub/internal/logging"
	"github.com/wso2/policyhub/internal/policy"
)

// PolicyHandler handles policy-related HTTP requests
type PolicyHandler struct {
	service *policy.Service
	logger  *logging.Logger
}

// NewPolicyHandler creates a new policy handler
func NewPolicyHandler(service *policy.Service, logger *logging.Logger) *PolicyHandler {
	return &PolicyHandler{
		service: service,
		logger:  logger,
	}
}

// ListPolicies handles GET /policies
func (h *PolicyHandler) ListPolicies(c *gin.Context) {
	h.logger.Info("List policies request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path))

	filters := policy.PolicyFilters{
		Search:     c.Query("search"),
		Categories: parseCommaSeparatedValues(c, "category", "categories"),
		Providers:  parseCommaSeparatedValues(c, "provider", "providers"),
		Offset:     getIntQuery(c, "offset", 0),
		Limit:      getIntQuery(c, "limit", constants.DefaultPageSize),
	}

	policies, pagination, err := h.service.ListPolicies(c.Request.Context(), filters)
	if err != nil {
		h.logger.Error("Failed to list policies",
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	// Convert to DTOs
	items := make([]dto.PolicyDTO, 0, len(policies))
	for _, p := range policies {
		items = append(items, h.toPolicyDTO(p))
	}

	paginationDTO := dto.PaginationDTO{
		Offset: filters.Offset,
		Limit:  filters.Limit,
		Total:  pagination.TotalItems,
	}

	h.logger.Info("List policies completed successfully",
		zap.Int("count", len(items)),
		zap.Int("total", pagination.TotalItems))

	middleware.SendSuccessWithPagination(c, items, len(items), paginationDTO)
}

// GetPolicySummary handles GET /policies/{name}
func (h *PolicyHandler) GetPolicySummary(c *gin.Context) {
	name := c.Param("name")

	h.logger.Info("Get policy summary request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("policy_name", name))

	policyVersion, err := h.service.GetPolicyWithLatestVersion(c.Request.Context(), name)
	if err != nil {
		h.logger.Error("Failed to get policy summary",
			zap.String("policy_name", name),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	policyData := h.toPolicyDTO(policyVersion)

	h.logger.Info("Get policy summary completed successfully",
		zap.String("policy_name", name))

	middleware.SendSuccess(c, policyData)
}

// ListPolicyVersions handles GET /policies/{name}/versions
func (h *PolicyHandler) ListPolicyVersions(c *gin.Context) {
	name := c.Param("name")
	offset := getIntQuery(c, "offset", 0)
	limit := getIntQuery(c, "limit", constants.DefaultPageSize)

	h.logger.Info("List policy versions request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("policy_name", name),
		zap.Int("offset", offset),
		zap.Int("limit", limit))

	versions, pagination, err := h.service.ListPolicyVersions(c.Request.Context(), name, offset, limit)
	if err != nil {
		h.logger.Error("Failed to list policy versions",
			zap.String("policy_name", name),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	// Convert to DTOs
	items := make([]dto.PolicyDTO, 0, len(versions))
	for _, v := range versions {
		items = append(items, h.toPolicyDTO(v))
	}

	paginationDTO := dto.PaginationDTO{
		Offset: offset,
		Limit:  limit,
		Total:  pagination.TotalItems,
	}

	h.logger.Info("List policy versions completed successfully",
		zap.String("policy_name", name),
		zap.Int("count", len(items)),
		zap.Int("total", pagination.TotalItems))

	middleware.SendSuccessWithPagination(c, items, len(items), paginationDTO)
}

// GetPolicyVersionDetail handles GET /policies/{name}/versions/{version}
func (h *PolicyHandler) GetPolicyVersionDetail(c *gin.Context) {
	name := c.Param("name")
	version := c.Param("version")

	h.logger.Info("Get policy version detail request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("policy_name", name),
		zap.String("version", version))

	// Get version detail
	policyVersion, err := h.service.GetPolicyVersion(c.Request.Context(), name, version)
	if err != nil {
		h.logger.Error("Failed to get policy version detail",
			zap.String("policy_name", name),
			zap.String("version", version),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	policyData := h.toPolicyDTO(policyVersion)

	h.logger.Info("Get policy version detail completed successfully",
		zap.String("policy_name", name),
		zap.String("version", version))

	middleware.SendSuccess(c, policyData)
}

// GetPolicyDefinition handles GET /policies/{name}/versions/{version}/definition
func (h *PolicyHandler) GetPolicyDefinition(c *gin.Context) {
	name := c.Param("name")
	version := c.Param("version")

	h.logger.Info("Get policy definition request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("policy_name", name),
		zap.String("version", version))

	definition, err := h.service.GetPolicyDefinition(c.Request.Context(), name, version)
	if err != nil {
		h.logger.Error("Failed to get policy definition",
			zap.String("policy_name", name),
			zap.String("version", version),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	h.logger.Info("Get policy definition completed successfully",
		zap.String("policy_name", name),
		zap.String("version", version))

	// Return raw YAML without envelope
	c.Data(constants.HTTPStatusOK, "text/yaml", definition)
}

// GetAllDocs handles GET /policies/{name}/versions/{version}/docs
// Returns the documentation index with relative storage paths
func (h *PolicyHandler) GetDocs(c *gin.Context) {
	name := c.Param("name")
	version := c.Param("version")

	h.logger.Info("Get documentation index request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("policy_name", name),
		zap.String("version", version))

	docsIndexInfo, err := h.service.GetDocsIndex(c.Request.Context(), name, version)
	if err != nil {
		h.logger.Error("Failed to get documentation index",
			zap.String("policy_name", name),
			zap.String("version", version),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	response := toDocsIndexResponseDTO(docsIndexInfo)

	h.logger.Info("Get documentation index completed successfully",
		zap.String("policy_name", name),
		zap.String("version", version),
		zap.Bool("has_index", docsIndexInfo.DocsIndex != nil))

	middleware.SendSuccess(c, response)
}

// GetCategories handles GET /policies/categories
func (h *PolicyHandler) GetCategories(c *gin.Context) {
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

// GetProviders handles GET /policies/providers
func (h *PolicyHandler) GetProviders(c *gin.Context) {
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

// ResolvePolicies handles POST /policies/resolve
func (h *PolicyHandler) ResolvePolicies(c *gin.Context) {
	h.logger.Info("Resolve policies request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path))

	var req dto.ResolvePolicyRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Failed to bind resolve policies request",
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	// Prepare requests
	requests := make([]*policy.PolicyResolveRequest, 0, len(req))
	for _, item := range req {
		normalizedVersion := policy.NormalizeVersion(item.Version)

		// Default versionResolution to "minor" if not provided
		versionResolution := item.VersionResolution
		if versionResolution == "" {
			versionResolution = policy.VersionResolutionMinor
		}

		requests = append(requests, &policy.PolicyResolveRequest{
			Name:              item.Name,
			Version:           normalizedVersion,
			VersionResolution: versionResolution,
		})
	}

	// Resolve policies
	resolved, err := h.service.ResolvePolicyVersions(c.Request.Context(), requests)
	if err != nil {
		h.logger.Error("Failed to resolve policy versions",
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	// Convert to response DTO
	response := make([]dto.ResolvePolicyVersionResponse, 0, len(resolved))
	for _, item := range resolved {
		response = append(response, dto.ResolvePolicyVersionResponse{
			PolicyName: item.Name,
			Version:    item.Version,
		})
	}

	h.logger.Info("Resolve policies completed successfully",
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

// toPolicyDTO converts policy version to standardized DTO
func (h *PolicyHandler) toPolicyDTO(v *policy.PolicyVersion) dto.PolicyDTO {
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

	return dto.PolicyDTO{
		Name:        v.PolicyName,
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
func toDocsIndexResponseDTO(info *policy.DocsIndexInfo) dto.DocsIndexResponseDTO {
	if info == nil || info.DocsIndex == nil {
		return dto.DocsIndexResponseDTO{}
	}

	response := dto.DocsIndexResponseDTO{
		Policy:      info.DocsIndex.Policy,
		Version:     info.DocsIndex.Version,
		Entry:       info.DocsIndex.Entry,
		Navigation:  convertDocsPages(info.DocsIndex.Navigation),
		StoragePath: info.StoragePath,
	}

	return response
}

// convertDocsPages recursively converts DocsPage slices from domain to DTO with depth limit
func convertDocsPages(pages []policy.DocsPage) []dto.DocsPageDTO {
	return convertDocsPagesWithDepth(pages, 0, constants.MaxNavigationDepth)
}

// convertDocsPagesWithDepth recursively converts DocsPage slices with depth protection
func convertDocsPagesWithDepth(pages []policy.DocsPage, currentDepth int, maxDepth int) []dto.DocsPageDTO {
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
