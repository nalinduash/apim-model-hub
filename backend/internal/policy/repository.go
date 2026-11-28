/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package policy

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Repository defines the interface for policy data access
type Repository interface {
	ListPolicies(ctx context.Context, filters PolicyFilters) ([]*PolicyVersion, int, error)

	// Metadata operations
	GetDistinctCategories(ctx context.Context) ([]string, error)
	GetDistinctProviders(ctx context.Context) ([]string, error)

	GetPolicyVersion(ctx context.Context, name string, version string) (*PolicyVersion, error)
	GetPolicyDefinition(ctx context.Context, name string, version string) (string, error)
	GetDocsIndex(ctx context.Context, name string, version string) (*DocsIndexInfo, error)
	ListPolicyVersions(ctx context.Context, name string, offset, limit int) ([]*PolicyVersion, error)
	CountPolicyVersions(ctx context.Context, name string) (int, error)
	GetLatestPolicyVersion(ctx context.Context, name string) (*PolicyVersion, error)
	UpsertPolicyMinorVersion(ctx context.Context, version *PolicyMinorVersion) (*PolicyMinorVersion, error)

	CheckPatchVersionExists(ctx context.Context, policyName, patchVersion string) (bool, error)
	GetLatestPatchVersionForMinorVersion(ctx context.Context, policyName, minorVersion string) (*PolicyPatchVersion, error)
	GetPatchVersionDefinition(ctx context.Context, policyName, patchVersion string) (string, error)
	CreatePatchVersion(ctx context.Context, patchVersion *PolicyPatchVersion) (*PolicyPatchVersion, error)

	BulkGetPolicyVersionsByExact(ctx context.Context, requests []ExactVersionRequest) ([]ResolvePolicyVersion, error)
	BulkGetPolicyVersionsByLatestPatch(ctx context.Context, requests []PatchVersionRequest) ([]ResolvePolicyVersion, error)
	BulkGetPolicyVersionsByLatestMinor(ctx context.Context, requests []MinorVersionRequest) ([]ResolvePolicyVersion, error)
	BulkGetPolicyVersionsByLatestMajor(ctx context.Context, policyNames []string) ([]ResolvePolicyVersion, error)

	// Transaction management
	BeginTx(ctx context.Context) (pgx.Tx, error)

	// Transaction-aware methods for atomic operations
	UpsertPolicyMinorVersionTx(ctx context.Context, tx pgx.Tx, version *PolicyMinorVersion) (*PolicyMinorVersion, error)
	DeletePolicyDocsByVersionIDTx(ctx context.Context, tx pgx.Tx, versionID int32) error
	UpsertPolicyDocTx(ctx context.Context, tx pgx.Tx, doc *PolicyDoc) (*PolicyDoc, error)

	// DocVersion architecture methods
	AcquireAdvisoryLock(ctx context.Context, tx pgx.Tx, policyName, version string) error
	GetCurrentDocVersion(ctx context.Context, policyName, version string) (int32, error)
}
