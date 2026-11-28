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
	"context"
)

// Repository defines the interface for model data access
type Repository interface {
	ListModels(ctx context.Context, filters ModelFilters) ([]*Model, int, error)
	GetModel(ctx context.Context, providerName, name string) (*Model, error)

	// Pricing operations
	GetPricing(ctx context.Context) (map[string]map[string]any, error)
}
