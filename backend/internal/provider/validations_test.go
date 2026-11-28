/*
 * Copyright (c) 2026, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package provider

import (
	"strings"
	"testing"
)

func TestValidateProviderName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"simple", "openai", false},
		{"with hyphen", "azure-openai", false},
		{"with digits", "gpt4all", false},
		{"empty", "", true},
		{"upper case", "OpenAI", true},
		{"leading hyphen", "-openai", true},
		{"slash", "openai/v1", true},
		{"too long", strings.Repeat("a", 65), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateProviderName(tt.input); (err != nil) != tt.wantErr {
				t.Errorf("ValidateProviderName(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestValidateVersions(t *testing.T) {
	if err := ValidateMinorVersion("1.0"); err != nil {
		t.Errorf("ValidateMinorVersion(1.0) = %v", err)
	}
	for _, bad := range []string{"", "1", "1.0.0", "v1.0", "a.b"} {
		if err := ValidateMinorVersion(bad); err == nil {
			t.Errorf("ValidateMinorVersion(%q) accepted", bad)
		}
	}
	if err := ValidatePatchVersion("1.0.0"); err != nil {
		t.Errorf("ValidatePatchVersion(1.0.0) = %v", err)
	}
	for _, bad := range []string{"", "1.0", "1.0.0.0"} {
		if err := ValidatePatchVersion(bad); err == nil {
			t.Errorf("ValidatePatchVersion(%q) accepted", bad)
		}
	}
}

func TestValidateModelName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"simple", "gpt-4o", false},
		{"with slash", "1024-x-1024/dall-e-2", false},
		{"with colon", "ft:gpt-4-0613", false},
		{"empty", "", true},
		{"blank", "   ", true},
		{"control character", "gpt\n4o", true},
		{"too long", strings.Repeat("a", 256), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateModelName(tt.input); (err != nil) != tt.wantErr {
				t.Errorf("ValidateModelName(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestValidateModelStatus(t *testing.T) {
	for _, status := range []string{ModelStatusUnverified, ModelStatusCrossChecked, ModelStatusVerified} {
		if err := ValidateModelStatus(status); err != nil {
			t.Errorf("ValidateModelStatus(%q) = %v", status, err)
		}
	}
	for _, bad := range []string{"", "Verified", "checked"} {
		if err := ValidateModelStatus(bad); err == nil {
			t.Errorf("ValidateModelStatus(%q) accepted", bad)
		}
	}
}

func TestValidateHostingTypes(t *testing.T) {
	allowed := []string{"hosted", "self-hosted"}
	if err := ValidateHostingTypes(nil, allowed); err != nil {
		t.Errorf("empty hosting types rejected: %v", err)
	}
	if err := ValidateHostingTypes([]string{"Hosted", " self-hosted "}, allowed); err != nil {
		t.Errorf("allowed hosting types rejected: %v", err)
	}
	if err := ValidateHostingTypes([]string{"hosted", "cloud"}, allowed); err == nil {
		t.Error("unknown hosting type accepted")
	}
}

func TestValidateHostingAndOutboundTemplate(t *testing.T) {
	if err := ValidateHosting(""); err == nil {
		t.Error("empty hosting accepted")
	}
	if err := ValidateOutboundTemplate(""); err == nil {
		t.Error("empty outbound template accepted")
	}
	if err := ValidateOutboundTemplate(strings.Repeat("a", 101)); err == nil {
		t.Error("long outbound template accepted")
	}
	if err := ValidateOutboundTemplate("openai"); err != nil {
		t.Errorf("ValidateOutboundTemplate(openai) = %v", err)
	}
}
