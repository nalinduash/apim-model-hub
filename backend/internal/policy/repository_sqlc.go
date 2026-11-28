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
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wso2/policyhub/internal/constants"
	"github.com/wso2/policyhub/internal/db"
	"github.com/wso2/policyhub/internal/db/sqlc"
	"github.com/wso2/policyhub/internal/errs"
	"golang.org/x/mod/semver"
)

// tsqueryReservedChars strips everything but letters/digits from a search word.
// to_tsquery treats characters like & | ! ( ) : ' as query-language operators, so a
// word made of (or containing) them would otherwise produce invalid tsquery syntax.
var tsqueryReservedChars = regexp.MustCompile(`[^\p{L}\p{N}]+`)

// preprocessSearch converts user input to tsquery format with prefix matching
// Examples: "wor" -> "wor:*", "policy rate" -> "policy:* & rate:*"
func preprocessSearch(search string) string {
	if search == "" {
		return ""
	}

	words := strings.Fields(search)
	terms := make([]string, 0, len(words))
	for _, word := range words {
		clean := tsqueryReservedChars.ReplaceAllString(word, "")
		if clean == "" {
			continue
		}
		// Add prefix operator for each word
		terms = append(terms, clean+":*")
	}

	// Join with AND operator for multi-word searches
	return strings.Join(terms, " & ")
}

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

// Helper to convert *string to pgtype.Text
func ptrToPgtypeText(s *string) pgtype.Text {
	if s != nil {
		return pgtype.Text{String: *s, Valid: true}
	}
	return pgtype.Text{}
}

func pgtypeTextToPtr(text pgtype.Text) *string {
	if text.Valid {
		return &text.String
	}
	return nil
}

func parseStringArray(data []byte, fieldName string) ([]string, error) {
	if len(data) == 0 {
		return nil, nil
	}
	var values []string
	if err := json.Unmarshal(data, &values); err != nil {
		return nil, errs.NewDatabaseError(fmt.Sprintf("failed to unmarshal %s", fieldName), map[string]any{"error": err.Error()})
	}
	return values, nil
}

func parseStringArraySafe(data []byte, fieldName string) []string {
	values, _ := parseStringArray(data, fieldName)
	return values
}

// Conversion functions for row types that exclude tsvector fields
func rowToPolicyVersion(row sqlc.GetPolicyVersionRow) (*PolicyVersion, error) {
	categories, err := parseStringArray(row.Categories, "categories")
	if err != nil {
		return nil, err
	}

	description := pgtypeTextToPtr(row.Description)
	logoPath := pgtypeTextToPtr(row.LogoPath)
	bannerPath := pgtypeTextToPtr(row.BannerPath)
	docsChecksum := pgtypeTextToPtr(row.DocsChecksum)
	metadataChecksum := pgtypeTextToPtr(row.MetadataChecksum)

	return &PolicyVersion{
		ID:         row.ID,
		PolicyName: row.PolicyName,
		Version:    row.MinorVersion,
		IsLatest:   row.IsLatest.Bool,

		// All metadata fields
		DisplayName: row.DisplayName,
		Provider:    row.Provider,
		Description: description,
		Categories:  categories,
		LogoPath:    logoPath,
		BannerPath:  bannerPath,

		// Documentation fields
		DocsChecksum:     docsChecksum,
		MetadataChecksum: metadataChecksum,
		DocVersion:       row.DocVersion,

		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func latestRowToPolicyVersion(row sqlc.GetLatestPolicyVersionRow) (*PolicyVersion, error) {
	categories, err := parseStringArray(row.Categories, "categories")
	if err != nil {
		return nil, err
	}

	description := pgtypeTextToPtr(row.Description)
	logoPath := pgtypeTextToPtr(row.LogoPath)
	bannerPath := pgtypeTextToPtr(row.BannerPath)
	docsChecksum := pgtypeTextToPtr(row.DocsChecksum)
	metadataChecksum := pgtypeTextToPtr(row.MetadataChecksum)

	return &PolicyVersion{
		ID:         row.ID,
		PolicyName: row.PolicyName,
		Version:    row.MinorVersion,
		IsLatest:   row.IsLatest.Bool,

		// All metadata fields
		DisplayName: row.DisplayName,
		Provider:    row.Provider,
		Description: description,
		Categories:  categories,
		LogoPath:    logoPath,
		BannerPath:  bannerPath,

		// Documentation fields
		DocsChecksum:     docsChecksum,
		MetadataChecksum: metadataChecksum,
		DocVersion:       row.DocVersion,

		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func listRowToPolicyVersion(row sqlc.ListPolicyVersionsRow) (*PolicyVersion, error) {
	categories, err := parseStringArray(row.Categories, "categories")
	if err != nil {
		return nil, err
	}

	description := pgtypeTextToPtr(row.Description)
	logoPath := pgtypeTextToPtr(row.LogoPath)
	bannerPath := pgtypeTextToPtr(row.BannerPath)
	docsChecksum := pgtypeTextToPtr(row.DocsChecksum)
	metadataChecksum := pgtypeTextToPtr(row.MetadataChecksum)

	return &PolicyVersion{
		ID:         row.ID,
		PolicyName: row.PolicyName,
		Version:    row.MinorVersion,
		IsLatest:   row.IsLatest.Bool,

		// All metadata fields
		DisplayName: row.DisplayName,
		Provider:    row.Provider,
		Description: description,
		Categories:  categories,
		LogoPath:    logoPath,
		BannerPath:  bannerPath,

		// Documentation fields
		DocsChecksum:     docsChecksum,
		MetadataChecksum: metadataChecksum,
		DocVersion:       row.DocVersion,

		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func sqlcToResolvePolicyVersionFromExact(row sqlc.ResolvePoliciesExactRow) (ResolvePolicyVersion, error) {
	return ResolvePolicyVersion{
		PolicyName: row.PolicyName.(string),
		Version:    row.Version,
	}, nil
}

func sqlcToResolvePolicyVersionFromMajor(row sqlc.ResolvePoliciesMajorRow) (ResolvePolicyVersion, error) {
	return ResolvePolicyVersion{
		PolicyName: row.PolicyName,
		Version:    row.Version,
	}, nil
}

func sqlcToResolvePolicyVersionFromMinor(row sqlc.ResolvePoliciesMinorRow) (ResolvePolicyVersion, error) {
	return ResolvePolicyVersion{
		PolicyName: row.PolicyName.(string),
		Version:    row.Version,
	}, nil
}

func sqlcToResolvePolicyVersionFromPatch(row sqlc.ResolvePoliciesPatchRow) (ResolvePolicyVersion, error) {
	return ResolvePolicyVersion{
		PolicyName: row.PolicyName.(string),
		Version:    row.Version,
	}, nil
}

// filterRowToPolicyVersion converts FilterPoliciesByMultipleRow to PolicyVersion
func filterRowToPolicyVersion(row sqlc.FilterPoliciesByMultipleRow) (*PolicyVersion, error) {
	categories, err := parseStringArray(row.Categories, "categories")
	if err != nil {
		return nil, err
	}

	description := pgtypeTextToPtr(row.Description)
	logoPath := pgtypeTextToPtr(row.LogoPath)
	bannerPath := pgtypeTextToPtr(row.BannerPath)

	return &PolicyVersion{
		ID:         row.ID,
		PolicyName: row.PolicyName,
		Version:    row.MinorVersion,
		IsLatest:   row.IsLatest.Bool,

		// All metadata fields
		DisplayName: row.DisplayName,
		Provider:    row.Provider,
		Description: description,
		Categories:  categories,
		LogoPath:    logoPath,
		BannerPath:  bannerPath,

		DocVersion: row.DocVersion,

		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

// Policy operations

func (r *SQLCRepository) ListPolicies(ctx context.Context, filters PolicyFilters) ([]*PolicyVersion, int, error) {
	q := r.queries
	offset := int32(filters.Offset)
	limit := int32(filters.Limit)

	var policies []*PolicyVersion
	var total int

	if filters.Search == "" && len(filters.Categories) == 0 && len(filters.Providers) == 0 {
		// Simple pagination only - use optimized combined query
		sqlcPolicies, err := q.ListPoliciesSimpleWithCount(ctx, sqlc.ListPoliciesSimpleWithCountParams{
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			return nil, 0, errs.NewDatabaseError("failed to list policies", map[string]any{"error": err.Error()})
		}
		policies = make([]*PolicyVersion, 0, len(sqlcPolicies))
		for _, sp := range sqlcPolicies {
			p, err := filterRowToPolicyVersion(sqlc.FilterPoliciesByMultipleRow{
				ID:           sp.ID,
				PolicyName:   sp.PolicyName,
				MinorVersion: sp.MinorVersion,
				IsLatest:     sp.IsLatest,
				DisplayName:  sp.DisplayName,
				Provider:     sp.Provider,
				Description:  sp.Description,
				Categories:   sp.Categories,
				LogoPath:     sp.LogoPath,
				BannerPath:   sp.BannerPath,
				DocVersion:   sp.DocVersion,
				CreatedAt:    sp.CreatedAt,
				UpdatedAt:    sp.UpdatedAt,
			})
			if err != nil {
				return nil, 0, err
			}
			policies = append(policies, p)
		}
		if len(sqlcPolicies) > 0 {
			total = int(sqlcPolicies[0].TotalCount)
		}
	} else if filters.Search == "" {
		// Filtered by categories/providers only - use optimized combined query
		sqlcPolicies, err := q.ListPoliciesFilteredWithCount(ctx, sqlc.ListPoliciesFilteredWithCountParams{
			Column1: filters.Categories,
			Column2: filters.Providers,
			Limit:   limit,
			Offset:  offset,
		})
		if err != nil {
			return nil, 0, errs.NewDatabaseError("failed to list policies", map[string]any{"error": err.Error()})
		}
		policies = make([]*PolicyVersion, 0, len(sqlcPolicies))
		for _, sp := range sqlcPolicies {
			p, err := filterRowToPolicyVersion(sqlc.FilterPoliciesByMultipleRow{
				ID:           sp.ID,
				PolicyName:   sp.PolicyName,
				MinorVersion: sp.MinorVersion,
				IsLatest:     sp.IsLatest,
				DisplayName:  sp.DisplayName,
				Provider:     sp.Provider,
				Description:  sp.Description,
				Categories:   sp.Categories,
				LogoPath:     sp.LogoPath,
				BannerPath:   sp.BannerPath,
				DocVersion:   sp.DocVersion,
				CreatedAt:    sp.CreatedAt,
				UpdatedAt:    sp.UpdatedAt,
			})
			if err != nil {
				return nil, 0, err
			}
			policies = append(policies, p)
		}
		if len(sqlcPolicies) > 0 {
			total = int(sqlcPolicies[0].TotalCount)
		}
	} else {
		// Search case - use complex query with full-text search
		search := preprocessSearch(filters.Search)
		sqlcPolicies, err := q.FilterPoliciesByMultiple(ctx, sqlc.FilterPoliciesByMultipleParams{
			ToTsquery: search,
			Column2:   filters.Categories,
			Column3:   filters.Providers,
			Limit:     limit,
			Offset:    offset,
		})
		if err != nil {
			return nil, 0, errs.NewDatabaseError("failed to list policies", map[string]any{"error": err.Error()})
		}
		policies = make([]*PolicyVersion, 0, len(sqlcPolicies))
		for _, sp := range sqlcPolicies {
			p, err := filterRowToPolicyVersion(sp)
			if err != nil {
				return nil, 0, err
			}
			policies = append(policies, p)
		}
		if len(sqlcPolicies) > 0 {
			total = int(sqlcPolicies[0].TotalCount)
		}
	}

	return policies, total, nil
}

// Metadata operations

func (r *SQLCRepository) GetDistinctCategories(ctx context.Context) ([]string, error) {
	q := r.queries
	categories, err := q.GetDistinctCategories(ctx)
	if err != nil {
		return nil, errs.NewDatabaseError("failed to get distinct categories", map[string]any{"error": err.Error()})
	}

	return categories, nil
}

func (r *SQLCRepository) GetDistinctProviders(ctx context.Context) ([]string, error) {
	q := r.queries
	providers, err := q.GetDistinctProviders(ctx)
	if err != nil {
		return nil, errs.NewDatabaseError("failed to get distinct providers", map[string]any{"error": err.Error()})
	}

	return providers, nil
}

// PolicyVersion operations

func (r *SQLCRepository) GetPolicyVersion(ctx context.Context, name string, version string) (*PolicyVersion, error) {
	q := r.queries
	spv, err := q.GetPolicyVersion(ctx, sqlc.GetPolicyVersionParams{
		PolicyName:   name,
		MinorVersion: version,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errs.NewNotFoundError(errs.CodePolicyVersionNotFound, "Policy version not found", map[string]any{"policyName": name, "version": version})
		}
		return nil, errs.NewDatabaseError("failed to get policy version", map[string]any{"error": err.Error()})
	}
	pv, err := rowToPolicyVersion(spv)
	if err != nil {
		return nil, err
	}
	return pv, nil
}

func (r *SQLCRepository) GetPolicyDefinition(ctx context.Context, name string, version string) (string, error) {
	q := r.queries
	definitionYAML, err := q.GetPolicyDefinition(ctx, sqlc.GetPolicyDefinitionParams{
		PolicyName:         name,
		MinorVersionString: pgtype.Text{String: version, Valid: true},
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return "", errs.NewNotFoundError(errs.CodePolicyVersionNotFound, "Policy version not found", map[string]any{"policyName": name, "version": version})
		}
		return "", errs.NewDatabaseError("failed to get policy definition", map[string]any{"error": err.Error()})
	}
	return definitionYAML, nil
}

// GetDocsIndex retrieves only the docs_index for a policy version (optimized query)
func (r *SQLCRepository) GetDocsIndex(ctx context.Context, name string, version string) (*DocsIndexInfo, error) {
	q := r.queries
	result, err := q.GetDocsIndex(ctx, sqlc.GetDocsIndexParams{
		PolicyName:   name,
		MinorVersion: version,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errs.NewNotFoundError(errs.CodePolicyVersionNotFound, "Policy version not found", map[string]any{"policyName": name, "version": version})
		}
		return nil, errs.NewDatabaseError("failed to get docs index", map[string]any{"error": err.Error()})
	}

	// Check if docs_index is null or empty
	if len(result.DocsIndex) == 0 {
		return nil, errs.NewNotFoundError(errs.CodeDocsIndexNotFound, "Documentation index not found", map[string]any{"policyName": name, "version": version})
	}

	// Unmarshal with validation
	var docsIndex DocsIndex
	if err := json.Unmarshal(result.DocsIndex, &docsIndex); err != nil {
		return nil, errs.NewDatabaseError("failed to parse docs_index", map[string]any{"error": err.Error()})
	}

	// Validate schema
	if err := docsIndex.Validate(); err != nil {
		return nil, errs.NewDatabaseError("invalid docs_index schema in database", map[string]any{"error": err.Error()})
	}

	return &DocsIndexInfo{
		DocsIndex:  &docsIndex,
		DocVersion: result.DocVersion,
	}, nil
}

func (r *SQLCRepository) ListPolicyVersions(ctx context.Context, name string, offset, limit int) ([]*PolicyVersion, error) {
	q := r.queries
	offset32 := int32(offset)
	limit32 := int32(limit)

	spvs, err := q.ListPolicyVersions(ctx, sqlc.ListPolicyVersionsParams{
		PolicyName: name,
		Limit:      limit32,
		Offset:     offset32,
	})

	if err != nil {
		return nil, errs.NewDatabaseError("failed to list policy versions", map[string]any{"error": err.Error()})
	}

	versions := make([]*PolicyVersion, 0, len(spvs))
	for _, spv := range spvs {
		pv, err := listRowToPolicyVersion(spv)
		if err != nil {
			return nil, err
		}
		versions = append(versions, pv)
	}

	return versions, nil
}

func (r *SQLCRepository) CountPolicyVersions(ctx context.Context, name string) (int, error) {
	q := r.queries
	count, err := q.CountPolicyVersions(ctx, name)
	if err != nil {
		return 0, errs.NewDatabaseError("failed to count policy versions", map[string]any{"error": err.Error()})
	}
	return int(count), nil
}

func (r *SQLCRepository) GetLatestPolicyVersion(ctx context.Context, name string) (*PolicyVersion, error) {
	q := r.queries
	spv, err := q.GetLatestPolicyVersion(ctx, name)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errs.NewNotFoundError(errs.CodePolicyVersionNotFound, "No versions found for policy", map[string]any{"policyName": name})
		}
		return nil, errs.NewDatabaseError("failed to get latest policy version", map[string]any{"error": err.Error()})
	}
	pv, err := latestRowToPolicyVersion(spv)
	if err != nil {
		return nil, err
	}
	return pv, nil
}

// determineIsLatestInTransaction determines if a version should be latest within a transaction
func (r *SQLCRepository) determineIsLatestInTransaction(ctx context.Context, q *sqlc.Queries, policyName, newVersion string) (bool, error) {
	// Get the current latest version within this transaction
	currentLatest, err := q.GetLatestPolicyVersion(ctx, policyName)
	if err != nil {
		// If no versions exist yet, this is the first version and should be latest
		if err == pgx.ErrNoRows {
			return true, nil
		}
		return false, errs.NewDatabaseError("failed to get current latest version", map[string]any{"error": err.Error()})
	}

	// Compare versions semantically using semver
	result := semver.Compare(r.normalizeVersion(newVersion), r.normalizeVersion(currentLatest.MinorVersion))

	// Version should be latest if it's greater than or equal to the current latest
	// (equal handles re-syncing the current latest version itself, e.g. a metadata refresh)
	return result >= 0, nil
}

// normalizeVersion ensures version strings are in semver format (adds 'v' prefix and patch version if missing)
func (r *SQLCRepository) normalizeVersion(version string) string {
	if version == "" {
		return "v0.0.0"
	}

	// Remove 'v' prefix temporarily for processing
	hasPrefix := version[0] == 'v'
	if hasPrefix {
		version = version[1:]
	}

	// Ensure version has patch component for semver compliance
	// Convert "1.0" to "1.0.0", leave "1.0.0" unchanged
	parts := strings.Split(version, ".")
	if len(parts) == constants.MinorVersionComponents {
		version = version + ".0" // Add patch version
	}

	// Add 'v' prefix back
	return "v" + version
}

// UpsertPolicyMinorVersion upserts a policy minor version with all fields including checksums
func (r *SQLCRepository) UpsertPolicyMinorVersion(ctx context.Context, version *PolicyMinorVersion) (*PolicyMinorVersion, error) {
	// Use transaction to ensure atomicity
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, errs.NewDatabaseError("failed to start transaction", map[string]any{"error": err.Error()})
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Call the transaction-aware version
	result, err := r.UpsertPolicyMinorVersionTx(ctx, tx, version)
	if err != nil {
		return nil, err
	}

	// Commit transaction
	if err = tx.Commit(ctx); err != nil {
		return nil, errs.NewDatabaseError("failed to commit transaction", map[string]any{"error": err.Error()})
	}

	return result, nil
}

// CreatePatchVersion creates a new patch version with semantic validation
func (r *SQLCRepository) CreatePatchVersion(ctx context.Context, patchVersion *PolicyPatchVersion) (*PolicyPatchVersion, error) {
	// Simple semantic validation inline
	patchParts := strings.Split(patchVersion.Version, ".")
	if len(patchParts) != constants.SemverComponents {
		return nil, errs.NewValidationError("invalid patch version format", map[string]any{
			"version":  patchVersion.Version,
			"expected": "major.minor.patch",
		})
	}

	// Convert release date
	var releaseDate pgtype.Date
	if patchVersion.ReleaseDate != nil {
		releaseDate = pgtype.Date{Time: *patchVersion.ReleaseDate, Valid: true}
	}

	// Create the patch version
	row, err := r.queries.InsertPolicyPatchVersion(ctx, sqlc.InsertPolicyPatchVersionParams{
		PolicyName:     patchVersion.PolicyName,
		Version:        patchVersion.Version,
		DefinitionYaml: patchVersion.DefinitionYAML,
		ReleaseDate:    releaseDate,
	})
	if err != nil {
		return nil, errs.NewDatabaseError("failed to create patch version", map[string]any{"error": err.Error()})
	}

	// Convert back to domain model
	result := &PolicyPatchVersion{
		ID:             row.ID,
		PolicyName:     row.PolicyName,
		Version:        row.Version,
		DefinitionYAML: row.DefinitionYaml,
		CreatedAt:      row.CreatedAt.Time,
		UpdatedAt:      row.UpdatedAt.Time,
	}

	if row.ReleaseDate.Valid {
		result.ReleaseDate = &row.ReleaseDate.Time
	}
	if row.MajorVersion.Valid {
		result.MajorVersion = &row.MajorVersion.Int32
	}
	if row.MinorVersion.Valid {
		result.MinorVersion = &row.MinorVersion.Int32
	}
	if row.PatchVersion.Valid {
		result.PatchVersion = &row.PatchVersion.Int32
	}

	return result, nil
}

// upsertRowToPolicyMinorVersion converts UpsertPolicyMinorVersionRow to PolicyMinorVersion
func upsertRowToPolicyMinorVersion(row sqlc.UpsertPolicyMinorVersionRow) (*PolicyMinorVersion, error) {
	categories, err := parseStringArray(row.Categories, "categories")
	if err != nil {
		return nil, err
	}

	var docsIndex *DocsIndex
	if len(row.DocsIndex) > 0 {
		docsIndex = &DocsIndex{}
		if err := json.Unmarshal(row.DocsIndex, docsIndex); err != nil {
			return nil, err
		}
	}

	description := pgtypeTextToPtr(row.Description)
	logoPath := pgtypeTextToPtr(row.LogoPath)
	bannerPath := pgtypeTextToPtr(row.BannerPath)
	docsChecksum := pgtypeTextToPtr(row.DocsChecksum)
	metadataChecksum := pgtypeTextToPtr(row.MetadataChecksum)

	return &PolicyMinorVersion{
		ID:         row.ID,
		PolicyName: row.PolicyName,
		Version:    row.MinorVersion,
		IsLatest:   row.IsLatest.Bool,

		// All metadata fields
		DisplayName: row.DisplayName,
		Provider:    row.Provider,
		Description: description,
		Categories:  categories,
		LogoPath:    logoPath,
		BannerPath:  bannerPath,

		// Documentation fields
		DocsChecksum:     docsChecksum,
		MetadataChecksum: metadataChecksum,
		DocsIndex:        docsIndex,
		DocVersion:       row.DocVersion,

		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

// PolicyDoc operations

// UpsertPolicyDocTx creates or updates a documentation page within an existing transaction
func (r *SQLCRepository) UpsertPolicyDocTx(ctx context.Context, tx pgx.Tx, doc *PolicyDoc) (*PolicyDoc, error) {
	q := sqlc.New(tx)

	var extractedText string
	if doc.ExtractedText != nil {
		extractedText = *doc.ExtractedText
	}

	spd, err := q.UpsertPolicyDoc(ctx, sqlc.UpsertPolicyDocParams{
		PolicyMinorVersionID: doc.PolicyMinorVersionID,
		Page:                 doc.Page,
		ContentUrl:           doc.ContentURL,
		ExtractedText:        extractedText,
	})
	if err != nil {
		return nil, errs.NewDatabaseError("failed to upsert policy doc", map[string]any{"error": err.Error()})
	}
	return &PolicyDoc{
		ID:                   spd.ID,
		PolicyMinorVersionID: spd.PolicyMinorVersionID,
		Page:                 spd.Page,
		ContentURL:           spd.ContentUrl,
		CreatedAt:            spd.CreatedAt.Time,
		UpdatedAt:            spd.UpdatedAt.Time,
	}, nil
}

// Bulk strategy-based policy retrieval methods

func (r *SQLCRepository) BulkGetPolicyVersionsByExact(ctx context.Context, requests []ExactVersionRequest) ([]ResolvePolicyVersion, error) {
	if len(requests) == 0 {
		return []ResolvePolicyVersion{}, nil
	}

	// Extract policy names and versions
	policyNames := make([]string, len(requests))
	versions := make([]string, len(requests))
	for i, req := range requests {
		policyNames[i] = req.Name
		versions[i] = req.Version
	}

	q := r.queries
	rows, err := q.ResolvePoliciesExact(ctx, sqlc.ResolvePoliciesExactParams{
		Column1: policyNames,
		Column2: versions,
	})
	if err != nil {
		return nil, errs.NewDatabaseError("failed to resolve policies by exact version", map[string]any{"error": err.Error()})
	}

	// Convert to ResolvePolicyVersion
	resolveVersions := make([]ResolvePolicyVersion, 0, len(rows))
	for _, row := range rows {
		rpv, err := sqlcToResolvePolicyVersionFromExact(row)
		if err != nil {
			return nil, err
		}
		resolveVersions = append(resolveVersions, rpv)
	}

	return resolveVersions, nil
}

func (r *SQLCRepository) BulkGetPolicyVersionsByLatestPatch(ctx context.Context, requests []PatchVersionRequest) ([]ResolvePolicyVersion, error) {
	if len(requests) == 0 {
		return []ResolvePolicyVersion{}, nil
	}

	// Extract policy names and base versions
	policyNames := make([]string, len(requests))
	baseVersions := make([]string, len(requests))
	for i, req := range requests {
		policyNames[i] = req.Name
		baseVersions[i] = fmt.Sprintf("%d.%d", req.MajorVersion, req.MinorVersion)
	}

	q := r.queries
	rows, err := q.ResolvePoliciesPatch(ctx, sqlc.ResolvePoliciesPatchParams{
		Column1: policyNames,
		Column2: baseVersions,
	})
	if err != nil {
		return nil, errs.NewDatabaseError("failed to resolve policies by latest patch", map[string]any{"error": err.Error()})
	}

	// Convert to ResolvePolicyVersion
	resolveVersions := make([]ResolvePolicyVersion, 0, len(rows))
	for _, row := range rows {
		rpv, err := sqlcToResolvePolicyVersionFromPatch(row)
		if err != nil {
			return nil, err
		}
		resolveVersions = append(resolveVersions, rpv)
	}

	return resolveVersions, nil
}

func (r *SQLCRepository) BulkGetPolicyVersionsByLatestMinor(ctx context.Context, requests []MinorVersionRequest) ([]ResolvePolicyVersion, error) {
	if len(requests) == 0 {
		return []ResolvePolicyVersion{}, nil
	}

	// Extract policy names and base versions
	policyNames := make([]string, len(requests))
	baseVersions := make([]string, len(requests))
	for i, req := range requests {
		policyNames[i] = req.Name
		baseVersions[i] = fmt.Sprintf("%d", req.MajorVersion)
	}

	q := r.queries
	rows, err := q.ResolvePoliciesMinor(ctx, sqlc.ResolvePoliciesMinorParams{
		Column1: policyNames,
		Column2: baseVersions,
	})
	if err != nil {
		return nil, errs.NewDatabaseError("failed to resolve policies by latest minor", map[string]any{"error": err.Error()})
	}

	// Convert to ResolvePolicyVersion
	resolveVersions := make([]ResolvePolicyVersion, 0, len(rows))
	for _, row := range rows {
		rpv, err := sqlcToResolvePolicyVersionFromMinor(row)
		if err != nil {
			return nil, err
		}
		resolveVersions = append(resolveVersions, rpv)
	}

	return resolveVersions, nil
}

func (r *SQLCRepository) BulkGetPolicyVersionsByLatestMajor(ctx context.Context, policyNames []string) ([]ResolvePolicyVersion, error) {
	if len(policyNames) == 0 {
		return []ResolvePolicyVersion{}, nil
	}

	q := r.queries
	rows, err := q.ResolvePoliciesMajor(ctx, policyNames)
	if err != nil {
		return nil, errs.NewDatabaseError("failed to resolve policies by latest major", map[string]any{"error": err.Error()})
	}

	// Convert to ResolvePolicyVersion
	resolveVersions := make([]ResolvePolicyVersion, 0, len(rows))
	for _, row := range rows {
		rpv, err := sqlcToResolvePolicyVersionFromMajor(row)
		if err != nil {
			return nil, err
		}
		resolveVersions = append(resolveVersions, rpv)
	}

	return resolveVersions, nil
}

// New methods for two-table architecture logic

// CheckPatchVersionExists checks if a patch version already exists
func (r *SQLCRepository) CheckPatchVersionExists(ctx context.Context, policyName, patchVersion string) (bool, error) {
	q := r.queries
	exists, err := q.CheckPatchVersionExists(ctx, sqlc.CheckPatchVersionExistsParams{
		PolicyName: policyName,
		Version:    patchVersion,
	})
	if err != nil {
		return false, errs.NewDatabaseError("failed to check patch version existence", map[string]any{
			"error":        err.Error(),
			"policyName":   policyName,
			"patchVersion": patchVersion,
		})
	}

	return exists, nil
}

// GetLatestPatchVersionForMinorVersion gets the latest patch version for a specific minor version
func (r *SQLCRepository) GetLatestPatchVersionForMinorVersion(ctx context.Context, policyName, minorVersion string) (*PolicyPatchVersion, error) {
	row, err := r.queries.GetLatestPatchVersionForMinorVersion(ctx, sqlc.GetLatestPatchVersionForMinorVersionParams{
		PolicyName:         policyName,
		MinorVersionString: pgtype.Text{String: minorVersion, Valid: true},
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, errs.NewDatabaseError("failed to get latest patch version for minor version", map[string]any{
			"error":        err.Error(),
			"policyName":   policyName,
			"minorVersion": minorVersion,
		})
	}

	// Convert to domain model
	result := &PolicyPatchVersion{
		ID:             row.ID,
		PolicyName:     row.PolicyName,
		Version:        row.Version,
		DefinitionYAML: row.DefinitionYaml,
		CreatedAt:      row.CreatedAt.Time,
		UpdatedAt:      row.UpdatedAt.Time,
	}

	if row.ReleaseDate.Valid {
		result.ReleaseDate = &row.ReleaseDate.Time
	}
	if row.MajorVersion.Valid {
		result.MajorVersion = &row.MajorVersion.Int32
	}
	if row.MinorVersion.Valid {
		result.MinorVersion = &row.MinorVersion.Int32
	}
	if row.PatchVersion.Valid {
		result.PatchVersion = &row.PatchVersion.Int32
	}
	if row.MinorVersionString.Valid {
		result.MinorVersionString = &row.MinorVersionString.String
	}

	return result, nil
}

// GetPatchVersionDefinition gets the definition YAML for a specific patch version
func (r *SQLCRepository) GetPatchVersionDefinition(ctx context.Context, policyName, patchVersion string) (string, error) {
	definition, err := r.queries.GetPatchVersionDefinition(ctx, sqlc.GetPatchVersionDefinitionParams{
		PolicyName: policyName,
		Version:    patchVersion,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return "", errs.NewNotFoundError(errs.CodePolicyVersionNotFound, "patch version definition not found", map[string]any{
				"policyName":   policyName,
				"patchVersion": patchVersion,
			})
		}
		return "", errs.NewDatabaseError("failed to get patch version definition", map[string]any{
			"error":        err.Error(),
			"policyName":   policyName,
			"patchVersion": patchVersion,
		})
	}

	return definition, nil
}

// DeletePolicyDocsByVersionIDTx removes all documentation for a specific version within an existing transaction
func (r *SQLCRepository) DeletePolicyDocsByVersionIDTx(ctx context.Context, tx pgx.Tx, versionID int32) error {
	q := sqlc.New(tx)
	return q.DeletePolicyDocsByVersionID(ctx, versionID)
}

// BeginTx starts a new database transaction
func (r *SQLCRepository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.db.Begin(ctx)
}

// UpsertPolicyMinorVersionTx upserts a policy minor version within an existing transaction
func (r *SQLCRepository) UpsertPolicyMinorVersionTx(ctx context.Context, tx pgx.Tx, version *PolicyMinorVersion) (*PolicyMinorVersion, error) {
	q := sqlc.New(tx)

	categoriesJSON, _ := json.Marshal(version.Categories)

	// Handle DocsIndex: only marshal if not nil, otherwise pass nil to preserve existing value
	var docsIndexJSON []byte
	if version.DocsIndex != nil {
		docsIndexJSON, _ = json.Marshal(version.DocsIndex)
	}

	// Determine if this version should be latest by comparing with current latest
	isLatest, err := r.determineIsLatestInTransaction(ctx, q, version.PolicyName, version.Version)
	if err != nil {
		return nil, err
	}

	// If this version should be the latest, clear all other latest flags first
	if isLatest {
		err = q.ClearAllLatestVersions(ctx, version.PolicyName)
		if err != nil {
			return nil, errs.NewDatabaseError("failed to clear latest versions", map[string]any{"error": err.Error()})
		}
	}

	// Set the correct is_latest flag for upsert
	version.IsLatest = isLatest
	spv, err := q.UpsertPolicyMinorVersion(ctx, sqlc.UpsertPolicyMinorVersionParams{
		PolicyName:       version.PolicyName,
		MinorVersion:     version.Version,
		IsLatest:         pgtype.Bool{Bool: version.IsLatest, Valid: true},
		DisplayName:      version.DisplayName,
		Provider:         version.Provider,
		Description:      ptrToPgtypeText(version.Description),
		Categories:       categoriesJSON,
		LogoPath:         ptrToPgtypeText(version.LogoPath),
		BannerPath:       ptrToPgtypeText(version.BannerPath),
		DocsChecksum:     ptrToPgtypeText(version.DocsChecksum),
		MetadataChecksum: ptrToPgtypeText(version.MetadataChecksum),
		DocsIndex:        docsIndexJSON,
		DocVersion:       version.DocVersion,
	})

	if err != nil {
		return nil, errs.NewDatabaseError("failed to upsert policy minor version", map[string]any{"error": err.Error()})
	}

	pv, err := upsertRowToPolicyMinorVersion(spv)
	if err != nil {
		return nil, err
	}
	return pv, nil
}

// AcquireAdvisoryLock acquires a transaction-scoped advisory lock at policy level
func (r *SQLCRepository) AcquireAdvisoryLock(ctx context.Context, tx pgx.Tx, policyName, version string) error {
	queries := r.queries.WithTx(tx)

	err := queries.AcquireAdvisoryLock(ctx, policyName)
	if err != nil {
		return errs.NewDatabaseError("failed to acquire advisory lock", map[string]any{
			"policy_name": policyName,
			"error":       err.Error(),
		})
	}
	return nil
}

// GetCurrentDocVersion gets the current doc_version for a policy version
func (r *SQLCRepository) GetCurrentDocVersion(ctx context.Context, policyName, version string) (int32, error) {
	docVersion, err := r.queries.GetCurrentDocVersion(ctx, sqlc.GetCurrentDocVersionParams{
		PolicyName:   policyName,
		MinorVersion: version,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return 0, errs.NewNotFoundError(errs.CodePolicyVersionNotFound, "policy version not found", map[string]any{
				"policy_name": policyName,
				"version":     version,
			})
		}
		return 0, errs.NewDatabaseError("failed to get current doc version", map[string]any{
			"policy_name": policyName,
			"version":     version,
			"error":       err.Error(),
		})
	}

	return docVersion, nil
}
