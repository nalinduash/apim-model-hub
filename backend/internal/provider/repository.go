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
	"context"

	"github.com/jackc/pgx/v5"
)

// Repository defines the interface for provider data access
type Repository interface {
	ListProviders(ctx context.Context, filters ProviderFilters) ([]*ProviderVersion, int, error)

	// Metadata operations
	GetDistinctHostingTypes(ctx context.Context) ([]string, error)
	GetDistinctOutboundTemplates(ctx context.Context) ([]string, error)

	GetProviderVersion(ctx context.Context, name string, version string) (*ProviderVersion, error)
	GetProviderDefinition(ctx context.Context, name string, version string) (string, error)
	GetProviderGatewayTemplate(ctx context.Context, name string, version string) (string, error)
	GetProviderPlatformTemplate(ctx context.Context, name string, version string) ([]byte, error)
	GetProviderIcon(ctx context.Context, name string, version string) ([]byte, error)
	ListProviderVersions(ctx context.Context, name string, offset, limit int) ([]*ProviderVersion, error)
	CountProviderVersions(ctx context.Context, name string) (int, error)
	GetLatestProviderVersion(ctx context.Context, name string) (*ProviderVersion, error)
	UpsertProviderMinorVersion(ctx context.Context, version *ProviderMinorVersion) (*ProviderMinorVersion, error)

	CheckPatchVersionExists(ctx context.Context, providerName, patchVersion string) (bool, error)
	GetLatestPatchVersionForMinorVersion(ctx context.Context, providerName, minorVersion string) (*ProviderPatchVersion, error)
	GetPatchVersionDefinition(ctx context.Context, providerName, patchVersion string) (string, error)
	CreatePatchVersion(ctx context.Context, patchVersion *ProviderPatchVersion) (*ProviderPatchVersion, error)

	BulkGetProviderVersionsByExact(ctx context.Context, requests []ExactVersionRequest) ([]ResolveProviderVersion, error)
	BulkGetProviderVersionsByLatestPatch(ctx context.Context, requests []PatchVersionRequest) ([]ResolveProviderVersion, error)
	BulkGetProviderVersionsByLatestMinor(ctx context.Context, requests []MinorVersionRequest) ([]ResolveProviderVersion, error)
	BulkGetProviderVersionsByLatestMajor(ctx context.Context, providerNames []string) ([]ResolveProviderVersion, error)

	// Transaction management
	BeginTx(ctx context.Context) (pgx.Tx, error)

	// Transaction-aware methods for atomic operations
	UpsertProviderMinorVersionTx(ctx context.Context, tx pgx.Tx, version *ProviderMinorVersion) (*ProviderMinorVersion, error)
	DeleteProviderModelsByVersionIDTx(ctx context.Context, tx pgx.Tx, versionID int32) error
	UpsertProviderModelTx(ctx context.Context, tx pgx.Tx, model *ProviderModel) (*ProviderModel, error)

	// Concurrency control methods
	AcquireAdvisoryLock(ctx context.Context, tx pgx.Tx, providerName, version string) error
}
