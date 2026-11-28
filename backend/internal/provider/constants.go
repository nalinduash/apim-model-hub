/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package provider

// Regular expressions for validation
const (
	ProviderNameRegex = `^[a-z0-9]+(-[a-z0-9]+)*$`
	MinorVersionRegex = `^\d+\.\d+$`
	PatchVersionRegex = `^\d+\.\d+\.\d+$`
)

// Model statuses (how far a model's pricing has been checked)
const (
	ModelStatusUnverified   = "unverified"
	ModelStatusCrossChecked = "cross-checked"
	ModelStatusVerified     = "verified"
)

// Version resolution types
const (
	VersionResolutionExact = "exact"
	VersionResolutionPatch = "patch"
	VersionResolutionMinor = "minor"
	VersionResolutionMajor = "major"
)
