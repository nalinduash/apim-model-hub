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
	"time"
)

// Model represents a model of a provider's latest version
type Model struct {
	ID           int32
	ProviderName string
	Name         string

	// Model fields
	Status          string
	Source          *string
	CheckedOn       *string
	DeprecationDate *string
	Successor       *string
	Pricing         map[string]any // The gateway's model_prices.json entry, as published

	CreatedAt time.Time
	UpdatedAt time.Time
}

// ModelFilters holds filter criteria for listing models
type ModelFilters struct {
	Search   string
	Provider string
	Status   string
	Sort     string
	Order    string
	Offset   int
	Limit    int
}
