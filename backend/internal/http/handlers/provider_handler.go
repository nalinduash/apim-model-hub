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
	"fmt"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/wso2/modelhub/internal/constants"
	"github.com/wso2/modelhub/internal/http/dto"
	"github.com/wso2/modelhub/internal/http/middleware"
	"github.com/wso2/modelhub/internal/logging"
	"github.com/wso2/modelhub/internal/provider"
	"github.com/wso2/modelhub/internal/validation"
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
		Search:            c.Query("search"),
		HostingTypes:      parseCommaSeparatedValues(c, "hosting", "hostingTypes"),
		OutboundTemplates: parseCommaSeparatedValues(c, "outboundTemplate", "outboundTemplates"),
		Offset:            getIntQuery(c, "offset", 0),
		Limit:             getIntQuery(c, "limit", constants.DefaultPageSize),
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

// GetProviderGatewayTemplate handles GET /providers/{name}/versions/{version}/templates/gateway
func (h *ProviderHandler) GetProviderGatewayTemplate(c *gin.Context) {
	name := c.Param("name")
	version := c.Param("version")

	h.logger.Info("Get provider gateway template request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("provider_name", name),
		zap.String("version", version))

	gatewayTemplate, err := h.service.GetProviderGatewayTemplate(c.Request.Context(), name, version)
	if err != nil {
		h.logger.Error("Failed to get provider gateway template",
			zap.String("provider_name", name),
			zap.String("version", version),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	h.logger.Info("Get provider gateway template completed successfully",
		zap.String("provider_name", name),
		zap.String("version", version))

	// Return raw YAML without envelope
	c.Data(constants.HTTPStatusOK, "text/yaml", gatewayTemplate)
}

// GetProviderPlatformTemplate handles GET /providers/{name}/versions/{version}/templates/platform
func (h *ProviderHandler) GetProviderPlatformTemplate(c *gin.Context) {
	name := c.Param("name")
	version := c.Param("version")

	h.logger.Info("Get provider platform template request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("provider_name", name),
		zap.String("version", version))

	platformTemplate, err := h.service.GetProviderPlatformTemplate(c.Request.Context(), name, version)
	if err != nil {
		h.logger.Error("Failed to get provider platform template",
			zap.String("provider_name", name),
			zap.String("version", version),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	h.logger.Info("Get provider platform template completed successfully",
		zap.String("provider_name", name),
		zap.String("version", version))

	// Return raw JSON without envelope
	c.Data(constants.HTTPStatusOK, "application/json", platformTemplate)
}

// GetProviderIcon handles GET /providers/{name}/versions/{version}/icon
// Returns the icon image published with the provider version
func (h *ProviderHandler) GetProviderIcon(c *gin.Context) {
	name := c.Param("name")
	version := c.Param("version")

	h.logger.Info("Get provider icon request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("provider_name", name),
		zap.String("version", version))

	icon, err := h.service.GetProviderIcon(c.Request.Context(), name, version)
	if err != nil {
		h.logger.Error("Failed to get provider icon",
			zap.String("provider_name", name),
			zap.String("version", version),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	h.logger.Info("Get provider icon completed successfully",
		zap.String("provider_name", name),
		zap.String("version", version))

	// Return raw image without envelope; SVG icons are detected as text
	contentType := validation.DetectMimeType(icon)
	if !strings.HasPrefix(contentType, "image/") {
		contentType = "image/svg+xml"
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(constants.HTTPStatusOK, contentType, icon)
}

// GetHostingTypes handles GET /providers/hosting-types
func (h *ProviderHandler) GetHostingTypes(c *gin.Context) {
	h.logger.Info("Get hosting types request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path))

	hostingTypes, err := h.service.GetDistinctHostingTypes(c.Request.Context())
	if err != nil {
		h.logger.Error("Failed to get hosting types",
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	h.logger.Info("Get hosting types completed successfully",
		zap.Int("count", len(hostingTypes)))

	middleware.SendSuccess(c, hostingTypes)
}

// GetOutboundTemplates handles GET /providers/outbound-templates
func (h *ProviderHandler) GetOutboundTemplates(c *gin.Context) {
	h.logger.Info("Get outbound templates request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path))

	outboundTemplates, err := h.service.GetDistinctOutboundTemplates(c.Request.Context())
	if err != nil {
		h.logger.Error("Failed to get outbound templates",
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	h.logger.Info("Get outbound templates completed successfully",
		zap.Int("count", len(outboundTemplates)))

	middleware.SendSuccess(c, outboundTemplates)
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

	iconURL := ""
	if v.HasIcon {
		// Relative, so it resolves against wherever the API is mounted
		iconURL = fmt.Sprintf("providers/%s/versions/%s/icon", v.ProviderName, v.Version)
	}

	defaultURL := ""
	if v.DefaultURL != nil {
		defaultURL = *v.DefaultURL
	}

	var certification *dto.CertificationDTO
	if v.CertificationLevel != nil && *v.CertificationLevel != "" {
		certification = &dto.CertificationDTO{Level: *v.CertificationLevel}
		if v.CertificationSince != nil {
			certification.Since = *v.CertificationSince
		}
	}

	return dto.ProviderDTO{
		Name:             v.ProviderName,
		Version:          v.Version,
		DisplayName:      v.DisplayName,
		Description:      desc,
		Provider:         v.Provider,
		Hosting:          v.Hosting,
		OutboundTemplate: v.OutboundTemplate,
		DefaultURL:       defaultURL,
		Auth:             v.Auth,
		Links:            v.Links,
		Certification:    certification,
		ModelCount:       v.ModelCount,
		IconURL:          iconURL,
		IsLatest:         v.IsLatest,
	}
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
