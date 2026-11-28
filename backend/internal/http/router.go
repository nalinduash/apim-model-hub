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

	"github.com/wso2/policyhub/internal/config"
	"github.com/wso2/policyhub/internal/http/handlers"
	"github.com/wso2/policyhub/internal/http/middleware"
	"github.com/wso2/policyhub/internal/logging"
	"github.com/wso2/policyhub/internal/policy"
	"github.com/wso2/policyhub/internal/sync"
)

// Router sets up all HTTP routes
func SetupRouter(
	cfg *config.Config,
	policyService *policy.Service,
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
	policyHandler := handlers.NewPolicyHandler(policyService, logger)
	syncHandler := handlers.NewSyncHandler(syncService, logger)

	// API Version group
	apiV1 := router.Group("/api/v1")

	// Public routes under /api/v1
	// Policy routes
	apiV1.GET("/policies", validationMW.ValidatePagination(), policyHandler.ListPolicies)
	apiV1.POST("/policies/resolve", policyHandler.ResolvePolicies)

	// Metadata routes (must come before parameterized routes)
	apiV1.GET("/policies/categories", policyHandler.GetCategories)
	apiV1.GET("/policies/providers", policyHandler.GetProviders)

	// Parameterized policy routes
	apiV1.GET("/policies/:name", validationMW.ValidatePolicyName(), policyHandler.GetPolicySummary)
	apiV1.GET("/policies/:name/versions", validationMW.ValidatePolicyName(), validationMW.ValidatePagination(), policyHandler.ListPolicyVersions)
	apiV1.GET("/policies/:name/versions/:version", validationMW.ValidatePolicyName(), validationMW.ValidateMinorVersion(), policyHandler.GetPolicyVersionDetail)
	apiV1.GET("/policies/:name/versions/:version/definition", validationMW.ValidatePolicyName(), validationMW.ValidateMinorVersion(), policyHandler.GetPolicyDefinition)
	apiV1.GET("/policies/:name/versions/:version/docs", validationMW.ValidatePolicyName(), validationMW.ValidateMinorVersion(), policyHandler.GetDocs)

	// Internal routes under /api/v1/internal
	internal := apiV1.Group("/internal")
	internal.GET("/health", healthHandler.HealthCheck)

	// Policy PUBLISH endpoint - creates/updates policy metadata (minor version only)
	internal.POST("/policies/:name/versions/:version", validationMW.ValidatePolicyName(), validationMW.ValidateMinorVersion(), syncHandler.CreatePolicyVersion)

	// Policy RELEASE endpoint - notifies policy module release with definition (patch version)
	internal.POST("/policies/:name/versions/:version/release", validationMW.ValidatePolicyName(), validationMW.ValidatePatchVersion(), syncHandler.ReleasePolicyVersion)

	return router
}
