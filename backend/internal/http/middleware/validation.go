/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package middleware

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/wso2/modelhub/internal/constants"
	"github.com/wso2/modelhub/internal/errs"
	"github.com/wso2/modelhub/internal/logging"
	"github.com/wso2/modelhub/internal/provider"
)

// ValidationMiddleware provides common request validation
type ValidationMiddleware struct {
	logger *logging.Logger
}

// NewValidationMiddleware creates a new validation middleware
func NewValidationMiddleware(logger *logging.Logger) *ValidationMiddleware {
	return &ValidationMiddleware{
		logger: logger,
	}
}

// ValidateProviderName validates provider name parameter
func (m *ValidationMiddleware) ValidateProviderName() gin.HandlerFunc {
	return func(c *gin.Context) {
		providerName := c.Param("name")
		if err := provider.ValidateProviderName(providerName); err != nil {
			m.logger.Error("Provider name validation failed",
				zap.String("provider_name", providerName),
				zap.Error(err))
			_ = c.Error(err)
			c.Abort()
			return
		}
		c.Next()
	}
}

// ValidateMinorVersion validates minor version parameter (x.x format)
func (m *ValidationMiddleware) ValidateMinorVersion() gin.HandlerFunc {
	return func(c *gin.Context) {
		version := c.Param("version")
		if err := provider.ValidateMinorVersion(version); err != nil {
			m.logger.Error("Minor version validation failed",
				zap.String("version", version),
				zap.Error(err))
			_ = c.Error(err)
			c.Abort()
			return
		}
		c.Next()
	}
}

// ValidatePatchVersion validates patch version parameter (x.x.x format)
func (m *ValidationMiddleware) ValidatePatchVersion() gin.HandlerFunc {
	return func(c *gin.Context) {
		version := c.Param("version")
		if err := provider.ValidatePatchVersion(version); err != nil {
			m.logger.Error("Patch version validation failed",
				zap.String("version", version),
				zap.Error(err))
			_ = c.Error(err)
			c.Abort()
			return
		}
		c.Next()
	}
}

// ValidatePagination validates pagination query parameters
func (m *ValidationMiddleware) ValidatePagination() gin.HandlerFunc {
	return func(c *gin.Context) {
		offset := getIntQuery(c, "offset", 0)
		limit := getIntQuery(c, "limit", constants.DefaultPageSize)

		if offset < 0 {
			m.logger.Error("Pagination validation failed: invalid offset",
				zap.Int("offset", offset))
			_ = c.Error(errs.NewValidationError("offset must be greater than or equal to 0", nil))
			c.Abort()
			return
		}

		if limit < constants.MinPageSize || limit > constants.MaxPageSize {
			m.logger.Error("Pagination validation failed: invalid limit",
				zap.Int("limit", limit),
				zap.Int("min_limit", constants.MinPageSize),
				zap.Int("max_limit", constants.MaxPageSize))
			_ = c.Error(errs.NewValidationError(
				fmt.Sprintf("limit must be between %d and %d", constants.MinPageSize, constants.MaxPageSize),
				map[string]any{
					"minLimit": constants.MinPageSize,
					"maxLimit": constants.MaxPageSize,
				},
			))
			c.Abort()
			return
		}

		c.Next()
	}
}

// getIntQuery gets an integer query parameter with a default value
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
