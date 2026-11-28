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
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wso2/modelhub/internal/db"
	"github.com/wso2/modelhub/internal/db/sqlc"
	"github.com/wso2/modelhub/internal/errs"
)

// SQLCRepository implements Repository using sqlc-generated code
type SQLCRepository struct {
	db      *db.DB
	queries *sqlc.Queries
}

// NewSQLCRepository creates a new SQLC-based repository
func NewSQLCRepository(database *db.DB) Repository {
	return &SQLCRepository{
		db:      database,
		queries: sqlc.New(database.Pool),
	}
}

func pgtypeTextToPtr(text pgtype.Text) *string {
	if text.Valid {
		return &text.String
	}
	return nil
}

// parsePricing decodes a pricing entry as published
func parsePricing(data []byte) (map[string]any, error) {
	pricing := map[string]any{}
	if len(data) == 0 {
		return pricing, nil
	}
	if err := json.Unmarshal(data, &pricing); err != nil {
		return nil, errs.NewDatabaseError("failed to unmarshal pricing", map[string]any{"error": err.Error()})
	}
	return pricing, nil
}

// Conversion functions for row types

func rowToModel(row sqlc.GetModelRow) (*Model, error) {
	pricing, err := parsePricing(row.Pricing)
	if err != nil {
		return nil, err
	}

	return &Model{
		ID:           row.ID,
		ProviderName: row.ProviderName,
		Name:         row.ModelName,

		// All model fields
		Status:          row.Status,
		Source:          pgtypeTextToPtr(row.Source),
		CheckedOn:       pgtypeTextToPtr(row.CheckedOn),
		DeprecationDate: pgtypeTextToPtr(row.DeprecationDate),
		Successor:       pgtypeTextToPtr(row.Successor),
		Pricing:         pricing,

		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

// Model operations

func (r *SQLCRepository) ListModels(ctx context.Context, filters ModelFilters) ([]*Model, int, error) {
	q := r.queries
	rows, err := q.ListModels(ctx, sqlc.ListModelsParams{
		ProviderName: filters.Provider,
		Status:       filters.Status,
		Search:       filters.Search,
		SortKey:      filters.Sort,
		Descending:   filters.Order == OrderDesc,
		PageOffset:   int32(filters.Offset),
		PageLimit:    int32(filters.Limit),
	})
	if err != nil {
		return nil, 0, errs.NewDatabaseError("failed to list models", map[string]any{"error": err.Error()})
	}

	models := make([]*Model, 0, len(rows))
	for _, row := range rows {
		m, err := rowToModel(sqlc.GetModelRow{
			ID:              row.ID,
			ProviderName:    row.ProviderName,
			ModelName:       row.ModelName,
			Status:          row.Status,
			Source:          row.Source,
			CheckedOn:       row.CheckedOn,
			DeprecationDate: row.DeprecationDate,
			Successor:       row.Successor,
			Pricing:         row.Pricing,
			CreatedAt:       row.CreatedAt,
			UpdatedAt:       row.UpdatedAt,
		})
		if err != nil {
			return nil, 0, err
		}
		models = append(models, m)
	}

	var total int
	if len(rows) > 0 {
		total = int(rows[0].TotalCount)
	}

	return models, total, nil
}

func (r *SQLCRepository) GetModel(ctx context.Context, providerName, name string) (*Model, error) {
	q := r.queries
	row, err := q.GetModel(ctx, sqlc.GetModelParams{
		ProviderName: providerName,
		ModelName:    name,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errs.NewNotFoundError(errs.CodeModelNotFound, "Model not found", map[string]any{"providerName": providerName, "model": name})
		}
		return nil, errs.NewDatabaseError("failed to get model", map[string]any{"error": err.Error()})
	}
	return rowToModel(row)
}

// Pricing operations

// GetPricing returns the gateway's pricing file, keyed by model name
func (r *SQLCRepository) GetPricing(ctx context.Context) (map[string]map[string]any, error) {
	q := r.queries
	rows, err := q.ListPricing(ctx)
	if err != nil {
		return nil, errs.NewDatabaseError("failed to list pricing", map[string]any{"error": err.Error()})
	}

	pricing := make(map[string]map[string]any, len(rows))
	for _, row := range rows {
		entry, err := parsePricing(row.Pricing)
		if err != nil {
			return nil, err
		}
		pricing[row.ModelName] = entry
	}

	return pricing, nil
}
