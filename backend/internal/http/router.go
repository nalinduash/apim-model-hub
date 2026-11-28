/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package http

import (
	"github.com/gin-gonic/gin"

	"github.com/wso2/modelhub/internal/config"
	"github.com/wso2/modelhub/internal/http/handlers"
	"github.com/wso2/modelhub/internal/http/middleware"
	"github.com/wso2/modelhub/internal/logging"
	"github.com/wso2/modelhub/internal/model"
	"github.com/wso2/modelhub/internal/provider"
	"github.com/wso2/modelhub/internal/sync"
)

// Router sets up all HTTP routes
func SetupRouter(
	cfg *config.Config,
	providerService *provider.Service,
	modelService *model.Service,
	syncService *sync.Service,
	logger *logging.Logger,
) *gin.Engine {
	// Set Gin mode
	gin.SetMode(cfg.Server.GinMode)

	router := gin.New()

	// Global middleware
	router.Use(middleware.CORS(&cfg.CORS))
	router.Use(middleware.Recovery(logger))
	router.Use(middleware.Logger(logger))
	router.Use(middleware.ErrorHandler())

	// Validation middleware
	validationMW := middleware.NewValidationMiddleware(logger)

	// Handlers
	healthHandler := handlers.NewHealthHandler()
	providerHandler := handlers.NewProviderHandler(providerService, logger)
	modelHandler := handlers.NewModelHandler(modelService, logger)
	syncHandler := handlers.NewSyncHandler(syncService, logger)

	// API Version group
	apiV1 := router.Group("/api/v1")

	// Public routes under /api/v1
	// Provider routes
	apiV1.GET("/providers", validationMW.ValidatePagination(), providerHandler.ListProviders)
	apiV1.POST("/providers/resolve", providerHandler.ResolveProviders)

	// Metadata routes (must come before parameterized routes)
	apiV1.GET("/providers/hosting-types", providerHandler.GetHostingTypes)
	apiV1.GET("/providers/outbound-templates", providerHandler.GetOutboundTemplates)

	// Parameterized provider routes
	apiV1.GET("/providers/:name", validationMW.ValidateProviderName(), providerHandler.GetProviderSummary)
	apiV1.GET("/providers/:name/versions", validationMW.ValidateProviderName(), validationMW.ValidatePagination(), providerHandler.ListProviderVersions)
	apiV1.GET("/providers/:name/versions/:version", validationMW.ValidateProviderName(), validationMW.ValidateMinorVersion(), providerHandler.GetProviderVersionDetail)
	apiV1.GET("/providers/:name/versions/:version/definition", validationMW.ValidateProviderName(), validationMW.ValidateMinorVersion(), providerHandler.GetProviderDefinition)
	apiV1.GET("/providers/:name/versions/:version/templates/gateway", validationMW.ValidateProviderName(), validationMW.ValidateMinorVersion(), providerHandler.GetProviderGatewayTemplate)
	apiV1.GET("/providers/:name/versions/:version/templates/platform", validationMW.ValidateProviderName(), validationMW.ValidateMinorVersion(), providerHandler.GetProviderPlatformTemplate)
	apiV1.GET("/providers/:name/versions/:version/icon", validationMW.ValidateProviderName(), validationMW.ValidateMinorVersion(), providerHandler.GetProviderIcon)

	// Model routes. The model name may hold "/", so it takes the rest of the path
	apiV1.GET("/models", validationMW.ValidatePagination(), modelHandler.ListModels)
	apiV1.GET("/models/:provider/*model", modelHandler.GetModel)
	apiV1.GET("/pricing", modelHandler.GetPricing)

	// Internal routes under /api/v1/internal
	internal := apiV1.Group("/internal")
	internal.GET("/health", healthHandler.HealthCheck)

	// Provider PUBLISH endpoint - creates/updates provider metadata (minor version only)
	internal.POST("/providers/:name/versions/:version", validationMW.ValidateProviderName(), validationMW.ValidateMinorVersion(), syncHandler.CreateProviderVersion)

	// Provider RELEASE endpoint - notifies provider module release with definition and templates (patch version)
	internal.POST("/providers/:name/versions/:version/release", validationMW.ValidateProviderName(), validationMW.ValidatePatchVersion(), syncHandler.ReleaseProviderVersion)

	return router
}
