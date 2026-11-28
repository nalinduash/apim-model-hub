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
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/wso2/policyhub/internal/errs"
	"github.com/wso2/policyhub/internal/http/dto"
)

// ErrorHandler is a middleware that handles errors and formats responses
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Check if there are any errors
		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err

		// Check if it's an AppError
		appErr, ok := err.(*errs.AppError)
		if !ok {
			// Wrap unexpected errors
			appErr = errs.NewInternalError("An unexpected error occurred", map[string]any{
				"error": err.Error(),
			})
		}

		response := dto.ErrorResponse{
			Code:        appErr.HTTPStatus,
			Message:     appErr.Message,
			Description: appErr.Message, // Using message as description for now
			MoreInfo:    "",
			Error:       []string{}, // Empty array
		}

		c.JSON(appErr.HTTPStatus, response)
	}
}

// GetTraceID retrieves or creates a trace ID
func GetTraceID(c *gin.Context) string {
	if traceID, exists := c.Get("trace_id"); exists {
		return traceID.(string)
	}
	return uuid.New().String()
}

// GetRequestID retrieves or creates a request ID
func GetRequestID(c *gin.Context) string {
	if requestID, exists := c.Get("request_id"); exists {
		return requestID.(string)
	}
	return uuid.New().String()
}

// SendSuccess sends a successful response
func SendSuccess(c *gin.Context, data interface{}) {
	response := dto.BaseResponse{
		Data: data,
		Meta: dto.MetaDTO{
			TraceID:   GetTraceID(c),
			Timestamp: time.Now().UTC(),
			RequestID: GetRequestID(c),
		},
	}
	c.JSON(200, response)
}

// SendSuccessWithPagination sends a successful response with pagination
func SendSuccessWithPagination(c *gin.Context, data interface{}, count int, pagination dto.PaginationDTO) {
	response := dto.PaginatedResponse{
		Count:      count,
		Data:       data,
		Pagination: pagination,
		Meta: dto.MetaDTO{
			TraceID:   GetTraceID(c),
			Timestamp: time.Now().UTC(),
			RequestID: GetRequestID(c),
		},
	}
	c.JSON(200, response)
}
