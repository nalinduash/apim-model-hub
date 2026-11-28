/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */
package provider

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/wso2/modelhub/internal/constants"
	"github.com/wso2/modelhub/internal/errs"
)

var (
	providerNameRegex = regexp.MustCompile(ProviderNameRegex)
	minorVersionRegex = regexp.MustCompile(MinorVersionRegex)
	patchVersionRegex = regexp.MustCompile(PatchVersionRegex)
)

func validateNonEmptyMaxLen(value, field string, max int) *errs.AppError {
	value = strings.TrimSpace(value)

	if value == "" {
		return errs.NewValidationError(fmt.Sprintf("%s cannot be empty", field), nil)
	}
	if len(value) > max {
		return errs.NewValidationError(
			fmt.Sprintf("%s too long (max %d characters)", field, max),
			map[string]any{"maxLength": max},
		)
	}
	return nil
}

func validateVersionParts(version string) *errs.AppError {
	parts := strings.Split(version, ".")
	for _, part := range parts {
		if err := validateVersionNumber(part); err != nil {
			return err
		}
	}
	return nil
}

func validateVersionNumber(part string) *errs.AppError {
	if len(part) > 1 && part[0] == '0' {
		return errs.NewValidationError("version numbers cannot have leading zeros", map[string]any{"part": part})
	}

	n, err := strconv.Atoi(part)
	if err != nil {
		return errs.NewValidationError("invalid version number format", map[string]any{"part": part, "error": err.Error()})
	}

	if n < 0 {
		return errs.NewValidationError("version numbers cannot be negative", map[string]any{"number": n})
	}

	if n > constants.MaxVersionNumber {
		return errs.NewValidationError("version number too large", map[string]any{
			"number": n,
			"max":    constants.MaxVersionNumber,
		})
	}

	return nil
}

// ValidateProviderName validates a provider name
func ValidateProviderName(name string) *errs.AppError {
	name = strings.TrimSpace(name)

	if err := validateNonEmptyMaxLen(name, "provider name", constants.MaxProviderNameLength); err != nil {
		return err
	}

	if !providerNameRegex.MatchString(name) {
		return errs.NewValidationError(
			"provider name must contain only alphanumeric characters, hyphens, and underscores",
			map[string]any{"pattern": ProviderNameRegex},
		)
	}

	return nil
}

// ValidateMinorVersion validates x.x format
func ValidateMinorVersion(version string) *errs.AppError {
	version = strings.TrimSpace(version)

	if err := validateNonEmptyMaxLen(version, "minor version", constants.MaxVersionLength); err != nil {
		return err
	}

	if !minorVersionRegex.MatchString(version) {
		return errs.NewValidationError(
			"minor version must follow x.x format (e.g., 1.2)",
			map[string]any{"pattern": MinorVersionRegex},
		)
	}

	return validateVersionParts(version)
}

// ValidatePatchVersion validates x.x.x format
func ValidatePatchVersion(version string) *errs.AppError {
	version = strings.TrimSpace(version)

	if err := validateNonEmptyMaxLen(version, "patch version", constants.MaxVersionLength); err != nil {
		return err
	}

	if !patchVersionRegex.MatchString(version) {
		return errs.NewValidationError(
			"patch version must follow x.x.x format (e.g., 1.2.3)",
			map[string]any{"pattern": PatchVersionRegex},
		)
	}

	return validateVersionParts(version)
}

// ValidateDescription validates description length
func ValidateDescription(description string) *errs.AppError {
	if len(description) > constants.MaxDescriptionLength {
		return errs.NewValidationError(
			fmt.Sprintf("description too long (max %d characters)", constants.MaxDescriptionLength),
			map[string]any{"maxLength": constants.MaxDescriptionLength},
		)
	}
	return nil
}

// ValidateDisplayName validates display name
func ValidateDisplayName(displayName string) *errs.AppError {
	return validateNonEmptyMaxLen(
		displayName,
		"display name",
		constants.MaxDisplayNameLength,
	)
}

// ValidateProvider validates provider name
func ValidateProvider(provider string) *errs.AppError {
	return validateNonEmptyMaxLen(
		provider,
		"provider",
		constants.MaxProviderLength,
	)
}

// ValidateModelName validates a model name
// It may hold "/" and other punctuation, but no control characters
func ValidateModelName(name string) *errs.AppError {
	if err := validateNonEmptyMaxLen(strings.TrimSpace(name), "model name", constants.MaxModelNameLength); err != nil {
		return err
	}

	if strings.ContainsFunc(name, unicode.IsControl) {
		return errs.NewValidationError("model name contains invalid characters", nil)
	}

	return nil
}

// ValidateModelStatus validates a model status against the known statuses
func ValidateModelStatus(status string) *errs.AppError {
	switch status {
	case ModelStatusUnverified, ModelStatusCrossChecked, ModelStatusVerified:
		return nil
	default:
		return errs.NewValidationError(
			"invalid model status",
			map[string]any{
				"status":        status,
				"validStatuses": []string{ModelStatusUnverified, ModelStatusCrossChecked, ModelStatusVerified},
			},
		)
	}
}

// ValidateHosting validates hosting type
func ValidateHosting(hosting string) *errs.AppError {
	return validateNonEmptyMaxLen(
		hosting,
		"hosting",
		constants.MaxHostingLength,
	)
}

// ValidateOutboundTemplate validates outbound template
func ValidateOutboundTemplate(outboundTemplate string) *errs.AppError {
	return validateNonEmptyMaxLen(
		outboundTemplate,
		"outbound template",
		constants.MaxOutboundTemplateLength,
	)
}

// ValidateHostingTypes validates hosting types against allowed list
// Hosting types CAN be empty
func ValidateHostingTypes(hostingTypes, allowedHostingTypes []string) *errs.AppError {
	if len(hostingTypes) == 0 {
		return nil
	}

	allowed := make(map[string]struct{}, len(allowedHostingTypes))
	for _, a := range allowedHostingTypes {
		allowed[strings.ToLower(strings.TrimSpace(a))] = struct{}{}
	}

	for i, h := range hostingTypes {
		h = strings.ToLower(strings.TrimSpace(h))
		if _, ok := allowed[h]; !ok {
			return errs.NewValidationError(
				fmt.Sprintf("hosting type '%s' is not allowed", h),
				map[string]any{
					"index":    i,
					"provided": h,
					"allowed":  allowedHostingTypes,
				},
			)
		}
	}

	return nil
}

// ValidateSearch validates search query
func ValidateSearch(search string) *errs.AppError {
	if len(search) > constants.MaxSearchLength {
		return errs.NewValidationError(
			fmt.Sprintf("search term too long (max %d characters)", constants.MaxSearchLength),
			map[string]any{"maxLength": constants.MaxSearchLength},
		)
	}

	if strings.Count(search, "%") > constants.MaxWildcardCount {
		return errs.NewValidationError(
			"search term contains too many wildcard characters",
			nil,
		)
	}

	return nil
}

// ValidateVersionResolution validates version resolution strategy
func ValidateVersionResolution(resolution string) *errs.AppError {
	if resolution == "" {
		return nil
	}

	allowed := []string{
		VersionResolutionExact,
		VersionResolutionPatch,
		VersionResolutionMinor,
	}

	for _, v := range allowed {
		if resolution == v {
			return nil
		}
	}

	return errs.NewValidationError(
		"invalid version resolution strategy",
		map[string]any{
			"provided": resolution,
			"allowed":  allowed,
		},
	)
}

// NormalizeVersion removes leading 'v' and trims spaces
func NormalizeVersion(version string) string {
	version = strings.TrimSpace(version)
	return strings.TrimPrefix(version, "v")
}
