/*
 * Copyright (c) 2026, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package handlers

import (
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/wso2/modelhub/internal/constants"
	"github.com/wso2/modelhub/internal/http/dto"
	"github.com/wso2/modelhub/internal/http/middleware"
	"github.com/wso2/modelhub/internal/logging"
	"github.com/wso2/modelhub/internal/model"
)

// ModelHandler handles model-related HTTP requests
type ModelHandler struct {
	service *model.Service
	logger  *logging.Logger
}

// NewModelHandler creates a new model handler
func NewModelHandler(service *model.Service, logger *logging.Logger) *ModelHandler {
	return &ModelHandler{
		service: service,
		logger:  logger,
	}
}

// ListModels handles GET /models
func (h *ModelHandler) ListModels(c *gin.Context) {
	h.logger.Info("List models request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path))

	filters := model.ModelFilters{
		Search:   c.Query("search"),
		Provider: c.Query("provider"),
		Status:   c.Query("status"),
		Sort:     c.Query("sort"),
		Order:    c.Query("order"),
		Offset:   getIntQuery(c, "offset", 0),
		Limit:    getIntQuery(c, "limit", constants.DefaultPageSize),
	}

	models, pagination, err := h.service.ListModels(c.Request.Context(), filters)
	if err != nil {
		h.logger.Error("Failed to list models",
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	// Convert to DTOs
	items := make([]dto.ModelDTO, 0, len(models))
	for _, m := range models {
		items = append(items, toModelDTO(m))
	}

	paginationDTO := dto.PaginationDTO{
		Offset: pagination.Offset,
		Limit:  pagination.Limit,
		Total:  pagination.TotalItems,
	}

	h.logger.Info("List models completed successfully",
		zap.Int("count", len(items)),
		zap.Int("total", pagination.TotalItems))

	middleware.SendSuccessWithPagination(c, items, len(items), paginationDTO)
}

// GetModel handles GET /models/{provider}/{model}
// The model name may hold "/", so the last segment takes the rest of the path
func (h *ModelHandler) GetModel(c *gin.Context) {
	providerName := c.Param("provider")
	name := strings.TrimPrefix(c.Param("model"), "/")

	h.logger.Info("Get model request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("provider_name", providerName),
		zap.String("model", name))

	m, err := h.service.GetModel(c.Request.Context(), providerName, name)
	if err != nil {
		h.logger.Error("Failed to get model",
			zap.String("provider_name", providerName),
			zap.String("model", name),
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	h.logger.Info("Get model completed successfully",
		zap.String("provider_name", providerName),
		zap.String("model", name))

	middleware.SendSuccess(c, toModelDTO(m))
}

// GetPricing handles GET /pricing
// Returns the pricing file in the gateway's own format, so a gateway can pull it as it is
func (h *ModelHandler) GetPricing(c *gin.Context) {
	h.logger.Info("Get pricing request received",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path))

	pricing, err := h.service.GetPricing(c.Request.Context())
	if err != nil {
		h.logger.Error("Failed to get pricing",
			zap.Error(err))
		_ = c.Error(err)
		return
	}

	h.logger.Info("Get pricing completed successfully",
		zap.Int("count", len(pricing)))

	// Return raw JSON without envelope
	c.JSON(constants.HTTPStatusOK, pricing)
}

// toModelDTO converts a model to standardized DTO
func toModelDTO(m *model.Model) dto.ModelDTO {
	stringOrEmpty := func(value *string) string {
		if value == nil {
			return ""
		}
		return *value
	}

	return dto.ModelDTO{
		Provider:        m.ProviderName,
		Name:            m.Name,
		Status:          m.Status,
		Source:          stringOrEmpty(m.Source),
		CheckedOn:       stringOrEmpty(m.CheckedOn),
		DeprecationDate: stringOrEmpty(m.DeprecationDate),
		Successor:       stringOrEmpty(m.Successor),
		Pricing:         m.Pricing,
	}
}
