/*
 * Copyright (c) 2026, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package http

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/wso2/modelhub/internal/config"
	"github.com/wso2/modelhub/internal/logging"
	"github.com/wso2/modelhub/internal/model"
	"github.com/wso2/modelhub/internal/provider"
	"github.com/wso2/modelhub/internal/sync"
)

// newTestRouter builds the router over services without repositories, so a
// request that reaches a repository would panic. The requests below are all
// answered before that.
func newTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	logger, err := logging.NewLogger("error", "json")
	if err != nil {
		t.Fatalf("logger: %v", err)
	}
	cfg := &config.Config{
		Server:   config.ServerConfig{GinMode: gin.TestMode},
		CORS:     config.CORSConfig{AllowOrigins: []string{"*"}},
		Provider: config.ProviderConfig{ProviderResolveMaxBatchSize: 100},
	}
	providerService := provider.NewService(nil, logger, cfg)
	modelService := model.NewService(nil, logger)
	syncService := sync.NewService(logger, providerService)
	return SetupRouter(cfg, providerService, modelService, syncService, logger)
}

func TestRoutesAreRegistered(t *testing.T) {
	registered := map[string]bool{}
	for _, route := range newTestRouter(t).Routes() {
		registered[route.Method+" "+route.Path] = true
	}
	for _, want := range []string{
		"GET /api/v1/providers",
		"POST /api/v1/providers/resolve",
		"GET /api/v1/providers/hosting-types",
		"GET /api/v1/providers/outbound-templates",
		"GET /api/v1/providers/:name",
		"GET /api/v1/providers/:name/versions",
		"GET /api/v1/providers/:name/versions/:version",
		"GET /api/v1/providers/:name/versions/:version/definition",
		"GET /api/v1/providers/:name/versions/:version/templates/gateway",
		"GET /api/v1/providers/:name/versions/:version/templates/platform",
		"GET /api/v1/providers/:name/versions/:version/icon",
		"GET /api/v1/models",
		"GET /api/v1/models/:provider/*model",
		"GET /api/v1/pricing",
		"GET /api/v1/internal/health",
		"POST /api/v1/internal/providers/:name/versions/:version",
		"POST /api/v1/internal/providers/:name/versions/:version/release",
	} {
		if !registered[want] {
			t.Errorf("route %s is not registered", want)
		}
	}
}

func TestRequestsRejectedBeforeTheService(t *testing.T) {
	router := newTestRouter(t)
	for _, tt := range []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/api/v1/internal/health", http.StatusOK},
		{http.MethodGet, "/api/v1/providers/Open_AI", http.StatusBadRequest},
		{http.MethodGet, "/api/v1/providers/openai/versions/1.0.0", http.StatusBadRequest},
		{http.MethodGet, "/api/v1/providers/openai/versions/1.0/icon/extra", http.StatusNotFound},
		{http.MethodGet, "/api/v1/providers?limit=500", http.StatusBadRequest},
		{http.MethodGet, "/api/v1/providers?hosting=cloud", http.StatusBadRequest},
		{http.MethodGet, "/api/v1/models?sort=price", http.StatusBadRequest},
		{http.MethodGet, "/api/v1/models?status=checked", http.StatusBadRequest},
		{http.MethodGet, "/api/v1/models/Open_AI/gpt-4o", http.StatusBadRequest},
		{http.MethodPost, "/api/v1/internal/providers/openai/versions/1.0", http.StatusBadRequest},
		{http.MethodPost, "/api/v1/internal/providers/openai/versions/1.0.0/release", http.StatusBadRequest},
		{http.MethodGet, "/api/v1/nope", http.StatusNotFound},
	} {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d: %s", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}
