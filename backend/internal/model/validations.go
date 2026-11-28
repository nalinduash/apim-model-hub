/*
 * Copyright (c) 2026, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package model

import (
	"github.com/wso2/modelhub/internal/errs"
)

// ValidateSort validates the sort key of the model list
func ValidateSort(sort string) *errs.AppError {
	switch sort {
	case SortName, SortInputCost, SortOutputCost, SortContextWindow:
		return nil
	default:
		return errs.NewValidationError(
			"invalid sort key",
			map[string]any{
				"sort":      sort,
				"validKeys": []string{SortName, SortInputCost, SortOutputCost, SortContextWindow},
			},
		)
	}
}

// ValidateOrder validates the sort order of the model list
func ValidateOrder(order string) *errs.AppError {
	switch order {
	case OrderAsc, OrderDesc:
		return nil
	default:
		return errs.NewValidationError(
			"order must be asc or desc",
			map[string]any{"order": order},
		)
	}
}
