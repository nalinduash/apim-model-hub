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
	"errors"
	"net/http"
	"testing"

	"github.com/wso2/modelhub/internal/constants"
	"github.com/wso2/modelhub/internal/errs"
	"github.com/wso2/modelhub/internal/logging"
)

// fakeRepo records the filters it is asked for and returns canned results
type fakeRepo struct {
	calls   int
	filters ModelFilters
	models  []*Model
	total   int
	err     error
}

func (f *fakeRepo) ListModels(_ context.Context, filters ModelFilters) ([]*Model, int, error) {
	f.calls++
	f.filters = filters
	return f.models, f.total, f.err
}

func (f *fakeRepo) GetModel(_ context.Context, providerName, name string) (*Model, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return &Model{ProviderName: providerName, Name: name}, nil
}

func (f *fakeRepo) GetPricing(context.Context) (map[string]map[string]any, error) {
	f.calls++
	return map[string]map[string]any{"gpt-4o": {"input_cost_per_token": 2.5e-06}}, f.err
}

func newTestService(t *testing.T, repo Repository) *Service {
	t.Helper()
	logger, err := logging.NewLogger("error", "json")
	if err != nil {
		t.Fatalf("logger: %v", err)
	}
	return NewService(repo, logger)
}

func assertErrorStatus(t *testing.T, err error, status int) {
	t.Helper()
	var appErr *errs.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("error = %v, want an AppError with status %d", err, status)
	}
	if appErr.HTTPStatus != status {
		t.Fatalf("status = %d, want %d (%v)", appErr.HTTPStatus, status, appErr)
	}
}

func TestListModelsDefaults(t *testing.T) {
	repo := &fakeRepo{total: 3}
	_, pagination, err := newTestService(t, repo).ListModels(context.Background(), ModelFilters{Limit: 0})
	if err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	if repo.filters.Sort != SortName || repo.filters.Order != OrderAsc {
		t.Errorf("sort = %q %q, want name asc", repo.filters.Sort, repo.filters.Order)
	}
	if repo.filters.Limit != constants.DefaultPageSize {
		t.Errorf("limit = %d, want %d", repo.filters.Limit, constants.DefaultPageSize)
	}
	if pagination.TotalItems != 3 || pagination.TotalPages != 1 {
		t.Errorf("pagination = %+v", pagination)
	}
}

func TestListModelsRejectsInvalidFiltersBeforeTheRepository(t *testing.T) {
	for name, filters := range map[string]ModelFilters{
		"sort":     {Sort: "price"},
		"order":    {Order: "up"},
		"status":   {Status: "checked"},
		"provider": {Provider: "Open AI"},
	} {
		t.Run(name, func(t *testing.T) {
			repo := &fakeRepo{}
			_, _, err := newTestService(t, repo).ListModels(context.Background(), filters)
			assertErrorStatus(t, err, http.StatusBadRequest)
			if repo.calls != 0 {
				t.Errorf("repository called %d times", repo.calls)
			}
		})
	}
}

func TestListModelsHidesRepositoryFailures(t *testing.T) {
	repo := &fakeRepo{err: errors.New("connection refused")}
	_, _, err := newTestService(t, repo).ListModels(context.Background(), ModelFilters{})
	assertErrorStatus(t, err, http.StatusInternalServerError)
}

func TestGetModel(t *testing.T) {
	service := newTestService(t, &fakeRepo{})
	m, err := service.GetModel(context.Background(), "openai", "1024-x-1024/dall-e-2")
	if err != nil {
		t.Fatalf("GetModel: %v", err)
	}
	if m.Name != "1024-x-1024/dall-e-2" {
		t.Errorf("name = %q", m.Name)
	}

	_, err = service.GetModel(context.Background(), "Open AI", "gpt-4o")
	assertErrorStatus(t, err, http.StatusBadRequest)

	_, err = newTestService(t, &fakeRepo{err: errors.New("no rows")}).GetModel(context.Background(), "openai", "nope")
	assertErrorStatus(t, err, http.StatusNotFound)
}

func TestValidateSortAndOrder(t *testing.T) {
	for _, sort := range []string{SortName, SortInputCost, SortOutputCost, SortContextWindow} {
		if err := ValidateSort(sort); err != nil {
			t.Errorf("ValidateSort(%q) = %v", sort, err)
		}
	}
	if err := ValidateSort(""); err == nil {
		t.Error("empty sort accepted")
	}
	if err := ValidateOrder(OrderDesc); err != nil {
		t.Errorf("ValidateOrder(desc) = %v", err)
	}
	if err := ValidateOrder("DESC"); err == nil {
		t.Error("upper-case order accepted")
	}
}
