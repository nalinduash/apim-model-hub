/*
 * Copyright (c) 2026, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package sync

import (
	"testing"

	"github.com/wso2/modelhub/internal/logging"
	"github.com/wso2/modelhub/internal/provider"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	logger, err := logging.NewLogger("error", "json")
	if err != nil {
		t.Fatalf("logger: %v", err)
	}
	return NewService(logger, nil)
}

func validRequest() *ProviderCreationRequest {
	return &ProviderCreationRequest{
		ProviderName: "openai",
		Version:      "1.0",
		Metadata: ProviderMetadataRequest{
			Name:             "openai",
			DisplayName:      "OpenAI",
			Provider:         "WSO2",
			Hosting:          "hosted",
			OutboundTemplate: "openai",
		},
		ModelsFile: FileData{
			Filename: "models.json",
			Content:  `[{"name":"gpt-4o","status":"unverified","pricing":{"input_cost_per_token":2.5e-06}}]`,
		},
	}
}

func TestProviderCreationRequestValidate(t *testing.T) {
	if err := validRequest().Validate(); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}

	for name, change := range map[string]func(r *ProviderCreationRequest){
		"name mismatch":        func(r *ProviderCreationRequest) { r.Metadata.Name = "anthropic" },
		"bad version":          func(r *ProviderCreationRequest) { r.Version = "1.0.0" },
		"no display name":      func(r *ProviderCreationRequest) { r.Metadata.DisplayName = "" },
		"no hosting":           func(r *ProviderCreationRequest) { r.Metadata.Hosting = "" },
		"no outbound template": func(r *ProviderCreationRequest) { r.Metadata.OutboundTemplate = "" },
		"no models file":       func(r *ProviderCreationRequest) { r.ModelsFile = FileData{} },
	} {
		t.Run(name, func(t *testing.T) {
			req := validRequest()
			change(req)
			if err := req.Validate(); err == nil {
				t.Error("invalid request accepted")
			}
		})
	}
}

func TestParseModels(t *testing.T) {
	s := newTestService(t)

	models, err := s.parseModels(validRequest())
	if err != nil {
		t.Fatalf("parseModels: %v", err)
	}
	if len(models) != 1 || models[0].Name != "gpt-4o" || models[0].Source != nil {
		t.Errorf("models = %+v", models)
	}

	for name, content := range map[string]string{
		"not json":        `{`,
		"not an array":    `{"name":"gpt-4o"}`,
		"bad status":      `[{"name":"gpt-4o","status":"checked","pricing":{}}]`,
		"no pricing":      `[{"name":"gpt-4o","status":"unverified"}]`,
		"no name":         `[{"name":"","status":"unverified","pricing":{}}]`,
		"listed twice":    `[{"name":"a","status":"unverified","pricing":{}},{"name":"a","status":"verified","pricing":{}}]`,
		"control in name": "[{\"name\":\"a\\u0007\",\"status\":\"unverified\",\"pricing\":{}}]",
	} {
		t.Run(name, func(t *testing.T) {
			req := validRequest()
			req.ModelsFile.Content = content
			if _, err := s.parseModels(req); err == nil {
				t.Error("invalid models accepted")
			}
		})
	}

	req := validRequest()
	req.ModelsFile.Content = `[]`
	if models, err := s.parseModels(req); err != nil || len(models) != 0 {
		t.Errorf("empty models = %v, %v", models, err)
	}
}

func TestParseModelList(t *testing.T) {
	s := newTestService(t)

	req := validRequest()
	req.ModelsFile.Content = `{"apiVersion":"modelhub.api-platform.wso2.com/v1alpha1","kind":"ModelList","provider":"openai",` +
		`"models":[{"name":"gpt-4o","status":"verified","source":"https://openai.com/api/pricing","pricing":{"input_cost_per_token":2.5e-06}}]}`
	models, err := s.parseModels(req)
	if err != nil {
		t.Fatalf("parseModels: %v", err)
	}
	if len(models) != 1 || models[0].Name != "gpt-4o" || models[0].Status != "verified" {
		t.Errorf("models = %+v", models)
	}

	req.ModelsFile.Content = `{"kind":"ModelList","provider":"openai","models":[]}`
	if models, err := s.parseModels(req); err != nil || len(models) != 0 {
		t.Errorf("empty model list = %v, %v", models, err)
	}

	for name, content := range map[string]string{
		"other provider":  `{"kind":"ModelList","provider":"anthropic","models":[]}`,
		"no provider":     `{"kind":"ModelList","models":[]}`,
		"other kind":      `{"kind":"ProviderDefinition","provider":"openai","models":[]}`,
		"bad model":       `{"kind":"ModelList","provider":"openai","models":[{"name":"gpt-4o","status":"checked","pricing":{}}]}`,
		"models not list": `{"kind":"ModelList","provider":"openai","models":{}}`,
	} {
		t.Run(name, func(t *testing.T) {
			req := validRequest()
			req.ModelsFile.Content = content
			if _, err := s.parseModels(req); err == nil {
				t.Error("invalid model list accepted")
			}
		})
	}
}

func TestChecksumsAndUpdateType(t *testing.T) {
	s := newTestService(t)
	req := validRequest()

	models, metadata, err := s.computeChecksums(req)
	if err != nil {
		t.Fatalf("computeChecksums: %v", err)
	}

	// The icon is part of the metadata checksum, not the models checksum
	req.IconFile = &FileData{Filename: "icon.png", Content: "png"}
	models2, metadata2, _ := s.computeChecksums(req)
	if models2 != models || metadata2 == metadata {
		t.Error("an icon change must change only the metadata checksum")
	}

	existing := &provider.ProviderVersion{ModelsChecksum: &models, MetadataChecksum: &metadata}
	for _, tt := range []struct {
		name             string
		existing         *provider.ProviderVersion
		models, metadata string
		want             string
	}{
		{"new version", nil, models, metadata, UpdateTypeFullUpdate},
		{"same", existing, models, metadata, UpdateTypeNoChange},
		{"metadata changed", existing, models, metadata2, UpdateTypeMetadataOnly},
		{"models changed", existing, "other", metadata, UpdateTypeFullUpdate},
	} {
		if got := s.determineUpdateType(tt.existing, tt.models, tt.metadata); got != tt.want {
			t.Errorf("%s: determineUpdateType = %s, want %s", tt.name, got, tt.want)
		}
	}
}

func TestOptionalJSON(t *testing.T) {
	if toOptionalJSON(nil) != nil || toOptionalJSON([]byte("null")) != nil {
		t.Error("absent or null JSON must be nil")
	}
	if string(toOptionalJSON([]byte(`{"type":"apiKey"}`))) != `{"type":"apiKey"}` {
		t.Error("JSON document not passed through")
	}
}
