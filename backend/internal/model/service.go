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

	"github.com/wso2/modelhub/internal/constants"
	"github.com/wso2/modelhub/internal/errs"
	"github.com/wso2/modelhub/internal/logging"
	"github.com/wso2/modelhub/internal/provider"
)

// Service implements business logic for models
type Service struct {
	repo   Repository
	logger *logging.Logger
}

// NewService creates a new model service
func NewService(repo Repository, logger *logging.Logger) *Service {
	return &Service{
		repo:   repo,
		logger: logger,
	}
}

// ListModels retrieves a paginated list of models, from each provider's latest version only
func (s *Service) ListModels(ctx context.Context, filters ModelFilters) ([]*Model, *provider.PaginationInfo, error) {
	// Set defaults
	if filters.Sort == "" {
		filters.Sort = SortName
	}
	if filters.Order == "" {
		filters.Order = OrderAsc
	}

	// Validate filters
	if err := provider.ValidateSearch(filters.Search); err != nil {
		return nil, nil, err
	}
	if filters.Provider != "" {
		if err := provider.ValidateProviderName(filters.Provider); err != nil {
			return nil, nil, err
		}
	}
	if filters.Status != "" {
		if err := provider.ValidateModelStatus(filters.Status); err != nil {
			return nil, nil, err
		}
	}
	if err := ValidateSort(filters.Sort); err != nil {
		return nil, nil, err
	}
	if err := ValidateOrder(filters.Order); err != nil {
		return nil, nil, err
	}

	// Validate and set defaults
	if filters.Offset < 0 {
		filters.Offset = 0
	}
	if filters.Limit < constants.MinPageSize || filters.Limit > constants.MaxPageSize {
		filters.Limit = constants.DefaultPageSize
	}

	// Database filters to each provider's is_latest version, handles pagination,
	// and returns the total match count alongside the page in one call
	models, total, err := s.repo.ListModels(ctx, filters)
	if err != nil {
		return nil, nil, errs.SanitizeDatabaseError("listing models")
	}

	pagination := &provider.PaginationInfo{
		Offset:     filters.Offset,
		Limit:      filters.Limit,
		TotalItems: total,
		TotalPages: provider.CalculateTotalPages(total, filters.Limit),
	}

	return models, pagination, nil
}

// GetModel retrieves a model of a provider's latest version
func (s *Service) GetModel(ctx context.Context, providerName, name string) (*Model, error) {
	if err := provider.ValidateProviderName(providerName); err != nil {
		return nil, err
	}
	if err := provider.ValidateModelName(name); err != nil {
		return nil, err
	}

	m, err := s.repo.GetModel(ctx, providerName, name)
	if err != nil {
		return nil, errs.ModelNotFound(providerName, name)
	}

	return m, nil
}

// GetPricing retrieves the gateway's pricing file, keyed by model name
func (s *Service) GetPricing(ctx context.Context) (map[string]map[string]any, error) {
	pricing, err := s.repo.GetPricing(ctx)
	if err != nil {
		return nil, errs.SanitizeDatabaseError("getting pricing")
	}

	return pricing, nil
}
