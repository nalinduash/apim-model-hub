/*
 * Copyright (c) 2026, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package sync_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wso2/modelhub/internal/config"
	"github.com/wso2/modelhub/internal/db"
	"github.com/wso2/modelhub/internal/errs"
	"github.com/wso2/modelhub/internal/logging"
	"github.com/wso2/modelhub/internal/model"
	"github.com/wso2/modelhub/internal/provider"
	"github.com/wso2/modelhub/internal/sync"
)

// These tests publish through the sync service and read back through the
// provider and model services, against PostgreSQL. They run only when
// TEST_DATABASE_URL is set, each in a schema of its own, e.g.
//
//	TEST_DATABASE_URL='postgres://modelhub:modelhub@localhost:5433/modelhub?sslmode=disable' go test ./...

type services struct {
	providers *provider.Service
	models    *model.Service
	sync      *sync.Service
}

func newServices(t *testing.T) services {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()

	// A schema of its own, dropped when the test ends
	schema := fmt.Sprintf("test_%d", time.Now().UnixNano())
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(admin.Close)
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() { _, _ = admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE") })

	poolConfig, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	poolConfig.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)

	ddl, err := os.ReadFile("../db/schema.sql")
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	if _, err := pool.Exec(ctx, string(ddl)); err != nil {
		t.Fatalf("apply schema: %v", err)
	}

	logger, err := logging.NewLogger("error", "json")
	if err != nil {
		t.Fatalf("logger: %v", err)
	}
	database := &db.DB{Pool: pool}
	cfg := &config.Config{Provider: config.ProviderConfig{ProviderResolveMaxBatchSize: 100}}
	providerService := provider.NewService(provider.NewSQLCRepository(database), logger, cfg)
	return services{
		providers: providerService,
		models:    model.NewService(model.NewSQLCRepository(database), logger),
		sync:      sync.NewService(logger, providerService),
	}
}

func request(name, version, models string) *sync.ProviderCreationRequest {
	return &sync.ProviderCreationRequest{
		ProviderName: name,
		Version:      version,
		Metadata: sync.ProviderMetadataRequest{
			Name:             name,
			DisplayName:      name + " display",
			Provider:         "WSO2",
			Hosting:          "hosted",
			OutboundTemplate: "openai",
			DefaultURL:       "https://example.com/v1",
			Auth:             []byte(`{"type":"apiKey","header":"Authorization"}`),
		},
		ModelsFile: sync.FileData{Filename: "models.json", Content: models},
		IconFile:   &sync.FileData{Filename: "icon.png", Content: "\x89PNG\r\n\x1a\n"},
	}
}

const twoModels = `[
  {"name":"gpt-a","status":"unverified","pricing":{"input_cost_per_token":0.000001,"max_input_tokens":8000}},
  {"name":"1024-x-1024/dall-e-2","status":"verified","pricing":{"input_cost_per_pixel":1.9e-8}}
]`

func publish(t *testing.T, s services, req *sync.ProviderCreationRequest, wantStatus string) {
	t.Helper()
	result, err := s.sync.CreateProvider(context.Background(), req)
	if err != nil {
		t.Fatalf("CreateProvider(%s %s): %v", req.ProviderName, req.Version, err)
	}
	if result.Status != wantStatus {
		t.Fatalf("CreateProvider(%s %s) status = %s, want %s", req.ProviderName, req.Version, result.Status, wantStatus)
	}
}

func modelNames(t *testing.T, s services, filters model.ModelFilters) []string {
	t.Helper()
	models, _, err := s.models.ListModels(context.Background(), filters)
	if err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	names := make([]string, 0, len(models))
	for _, m := range models {
		names = append(names, m.Name)
	}
	return names
}

func TestPublishAndRead(t *testing.T) {
	s := newServices(t)
	ctx := context.Background()

	publish(t, s, request("openai", "1.0", twoModels), "published")

	providers, pagination, err := s.providers.ListProviders(ctx, provider.ProviderFilters{Limit: 20})
	if err != nil {
		t.Fatalf("ListProviders: %v", err)
	}
	if pagination.TotalItems != 1 || providers[0].ModelCount != 2 || !providers[0].HasIcon {
		t.Fatalf("providers = %+v, total %d", providers[0], pagination.TotalItems)
	}
	if string(providers[0].Auth) == "" || providers[0].DefaultURL == nil {
		t.Errorf("connection details not stored: %+v", providers[0])
	}

	// A model without the sort field sorts last
	if got := fmt.Sprint(modelNames(t, s, model.ModelFilters{Sort: model.SortInputCost, Order: model.OrderDesc})); got != "[gpt-a 1024-x-1024/dall-e-2]" {
		t.Errorf("models by input cost = %s", got)
	}

	m, err := s.models.GetModel(ctx, "openai", "1024-x-1024/dall-e-2")
	if err != nil || m.Status != "verified" || m.Pricing["input_cost_per_pixel"] != 1.9e-8 {
		t.Fatalf("GetModel = %+v, %v", m, err)
	}

	pricing, err := s.models.GetPricing(ctx)
	if err != nil || len(pricing) != 2 {
		t.Fatalf("GetPricing = %v, %v", pricing, err)
	}

	// The same files change nothing
	publish(t, s, request("openai", "1.0", twoModels), "no_change")

	// New metadata without an icon keeps the models and the stored icon
	req := request("openai", "1.0", twoModels)
	req.Metadata.Description = "changed"
	req.IconFile = nil
	publish(t, s, req, "metadata_updated")
	if v, _ := s.providers.GetProviderVersion(ctx, "openai", "1.0"); v.ModelCount != 2 || !v.HasIcon || *v.Description != "changed" {
		t.Errorf("after metadata update = %+v", v)
	}

	// New models replace the old ones
	publish(t, s, request("openai", "1.0", `[{"name":"gpt-b","status":"unverified","pricing":{}}]`), "published")
	if got := fmt.Sprint(modelNames(t, s, model.ModelFilters{})); got != "[gpt-b]" {
		t.Errorf("models after republish = %s", got)
	}
}

func TestReleaseStoresTheDefinitionAndTemplates(t *testing.T) {
	s := newServices(t)
	ctx := context.Background()

	publish(t, s, request("openai", "1.0", `[]`), "published")
	if err := s.sync.ReleaseProviderVersion(ctx, "openai", "1.0.0", "kind: ProviderDefinition\n", "kind: LlmProviderTemplate\n", []byte(`{"id":"openai"}`), "test"); err != nil {
		t.Fatalf("ReleaseProviderVersion: %v", err)
	}

	definition, err := s.providers.GetProviderDefinition(ctx, "openai", "1.0")
	if err != nil || string(definition) != "kind: ProviderDefinition\n" {
		t.Errorf("definition = %q, %v", definition, err)
	}
	gateway, err := s.providers.GetProviderGatewayTemplate(ctx, "openai", "1.0")
	if err != nil || string(gateway) != "kind: LlmProviderTemplate\n" {
		t.Errorf("gateway template = %q, %v", gateway, err)
	}
	platform, err := s.providers.GetProviderPlatformTemplate(ctx, "openai", "1.0")
	if err != nil || string(platform) != `{"id": "openai"}` {
		t.Errorf("platform template = %q, %v", platform, err)
	}

	// A released version is immutable
	err = s.sync.ReleaseProviderVersion(ctx, "openai", "1.0.0", "kind: ProviderDefinition\n", "kind: LlmProviderTemplate\n", nil, "test")
	var appErr *errs.AppError
	if !errors.As(err, &appErr) || appErr.HTTPStatus != http.StatusConflict {
		t.Errorf("second release error = %v, want a conflict", err)
	}
}

func TestNewerVersionBecomesLatest(t *testing.T) {
	s := newServices(t)
	ctx := context.Background()

	publish(t, s, request("openai", "1.0", twoModels), "published")
	publish(t, s, request("openai", "1.1", `[{"name":"gpt-c","status":"unverified","pricing":{}}]`), "published")

	latest, err := s.providers.GetProviderWithLatestVersion(ctx, "openai")
	if err != nil || latest.Version != "1.1" {
		t.Fatalf("latest = %+v, %v", latest, err)
	}

	// Only the latest version's models are served
	if got := fmt.Sprint(modelNames(t, s, model.ModelFilters{})); got != "[gpt-c]" {
		t.Errorf("models = %s", got)
	}
	if _, err := s.models.GetModel(ctx, "openai", "gpt-a"); err == nil {
		t.Error("a model of an older version is served")
	}
}
