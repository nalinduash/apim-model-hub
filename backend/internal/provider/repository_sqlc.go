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
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wso2/modelhub/internal/constants"
	"github.com/wso2/modelhub/internal/db"
	"github.com/wso2/modelhub/internal/db/sqlc"
	"github.com/wso2/modelhub/internal/errs"
	"golang.org/x/mod/semver"
)

// tsqueryReservedChars strips everything but letters/digits from a search word.
// to_tsquery treats characters like & | ! ( ) : ' as query-language operators, so a
// word made of (or containing) them would otherwise produce invalid tsquery syntax.
var tsqueryReservedChars = regexp.MustCompile(`[^\p{L}\p{N}]+`)

// preprocessSearch converts user input to tsquery format with prefix matching
// Examples: "wor" -> "wor:*", "provider rate" -> "provider:* & rate:*"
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

// Conversion functions for row types that exclude tsvector fields
func rowToProviderVersion(row sqlc.GetProviderVersionRow) (*ProviderVersion, error) {
	description := pgtypeTextToPtr(row.Description)
	modelsChecksum := pgtypeTextToPtr(row.ModelsChecksum)
	metadataChecksum := pgtypeTextToPtr(row.MetadataChecksum)

	return &ProviderVersion{
		ID:           row.ID,
		ProviderName: row.ProviderName,
		Version:      row.MinorVersion,
		IsLatest:     row.IsLatest.Bool,

		// All metadata fields
		DisplayName:      row.DisplayName,
		Provider:         row.Provider,
		Description:      description,
		Hosting:          row.Hosting,
		OutboundTemplate: row.OutboundTemplate,
		HasIcon:          row.HasIcon,
		ModelCount:       int(row.ModelCount),

		// Connection details and certification
		DefaultURL:         pgtypeTextToPtr(row.DefaultUrl),
		Auth:               row.Auth,
		Links:              row.Links,
		CertificationLevel: pgtypeTextToPtr(row.CertificationLevel),
		CertificationSince: pgtypeTextToPtr(row.CertificationSince),

		// Models and metadata checksums
		ModelsChecksum:   modelsChecksum,
		MetadataChecksum: metadataChecksum,

		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func latestRowToProviderVersion(row sqlc.GetLatestProviderVersionRow) (*ProviderVersion, error) {
	description := pgtypeTextToPtr(row.Description)
	modelsChecksum := pgtypeTextToPtr(row.ModelsChecksum)
	metadataChecksum := pgtypeTextToPtr(row.MetadataChecksum)

	return &ProviderVersion{
		ID:           row.ID,
		ProviderName: row.ProviderName,
		Version:      row.MinorVersion,
		IsLatest:     row.IsLatest.Bool,

		// All metadata fields
		DisplayName:      row.DisplayName,
		Provider:         row.Provider,
		Description:      description,
		Hosting:          row.Hosting,
		OutboundTemplate: row.OutboundTemplate,
		HasIcon:          row.HasIcon,
		ModelCount:       int(row.ModelCount),

		// Connection details and certification
		DefaultURL:         pgtypeTextToPtr(row.DefaultUrl),
		Auth:               row.Auth,
		Links:              row.Links,
		CertificationLevel: pgtypeTextToPtr(row.CertificationLevel),
		CertificationSince: pgtypeTextToPtr(row.CertificationSince),

		// Models and metadata checksums
		ModelsChecksum:   modelsChecksum,
		MetadataChecksum: metadataChecksum,

		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func listRowToProviderVersion(row sqlc.ListProviderVersionsRow) (*ProviderVersion, error) {
	description := pgtypeTextToPtr(row.Description)
	modelsChecksum := pgtypeTextToPtr(row.ModelsChecksum)
	metadataChecksum := pgtypeTextToPtr(row.MetadataChecksum)

	return &ProviderVersion{
		ID:           row.ID,
		ProviderName: row.ProviderName,
		Version:      row.MinorVersion,
		IsLatest:     row.IsLatest.Bool,

		// All metadata fields
		DisplayName:      row.DisplayName,
		Provider:         row.Provider,
		Description:      description,
		Hosting:          row.Hosting,
		OutboundTemplate: row.OutboundTemplate,
		HasIcon:          row.HasIcon,
		ModelCount:       int(row.ModelCount),

		// Connection details and certification
		DefaultURL:         pgtypeTextToPtr(row.DefaultUrl),
		Auth:               row.Auth,
		Links:              row.Links,
		CertificationLevel: pgtypeTextToPtr(row.CertificationLevel),
		CertificationSince: pgtypeTextToPtr(row.CertificationSince),

		// Models and metadata checksums
		ModelsChecksum:   modelsChecksum,
		MetadataChecksum: metadataChecksum,

		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func sqlcToResolveProviderVersionFromExact(row sqlc.ResolveProvidersExactRow) (ResolveProviderVersion, error) {
	return ResolveProviderVersion{
		ProviderName: row.ProviderName.(string),
		Version:      row.Version,
	}, nil
}

func sqlcToResolveProviderVersionFromMajor(row sqlc.ResolveProvidersMajorRow) (ResolveProviderVersion, error) {
	return ResolveProviderVersion{
		ProviderName: row.ProviderName,
		Version:      row.Version,
	}, nil
}

func sqlcToResolveProviderVersionFromMinor(row sqlc.ResolveProvidersMinorRow) (ResolveProviderVersion, error) {
	return ResolveProviderVersion{
		ProviderName: row.ProviderName.(string),
		Version:      row.Version,
	}, nil
}

func sqlcToResolveProviderVersionFromPatch(row sqlc.ResolveProvidersPatchRow) (ResolveProviderVersion, error) {
	return ResolveProviderVersion{
		ProviderName: row.ProviderName.(string),
		Version:      row.Version,
	}, nil
}

// filterRowToProviderVersion converts FilterProvidersByMultipleRow to ProviderVersion
func filterRowToProviderVersion(row sqlc.FilterProvidersByMultipleRow) (*ProviderVersion, error) {
	description := pgtypeTextToPtr(row.Description)

	return &ProviderVersion{
		ID:           row.ID,
		ProviderName: row.ProviderName,
		Version:      row.MinorVersion,
		IsLatest:     row.IsLatest.Bool,

		// All metadata fields
		DisplayName:      row.DisplayName,
		Provider:         row.Provider,
		Description:      description,
		Hosting:          row.Hosting,
		OutboundTemplate: row.OutboundTemplate,
		HasIcon:          row.HasIcon,
		ModelCount:       int(row.ModelCount),

		// Connection details and certification
		DefaultURL:         pgtypeTextToPtr(row.DefaultUrl),
		Auth:               row.Auth,
		Links:              row.Links,
		CertificationLevel: pgtypeTextToPtr(row.CertificationLevel),
		CertificationSince: pgtypeTextToPtr(row.CertificationSince),

		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

// Provider operations

func (r *SQLCRepository) ListProviders(ctx context.Context, filters ProviderFilters) ([]*ProviderVersion, int, error) {
	q := r.queries
	offset := int32(filters.Offset)
	limit := int32(filters.Limit)

	var providers []*ProviderVersion
	var total int

	if filters.Search == "" && len(filters.HostingTypes) == 0 && len(filters.OutboundTemplates) == 0 {
		// Simple pagination only - use optimized combined query
		sqlcProviders, err := q.ListProvidersSimpleWithCount(ctx, sqlc.ListProvidersSimpleWithCountParams{
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			return nil, 0, errs.NewDatabaseError("failed to list providers", map[string]any{"error": err.Error()})
		}
		providers = make([]*ProviderVersion, 0, len(sqlcProviders))
		for _, sp := range sqlcProviders {
			p, err := filterRowToProviderVersion(sqlc.FilterProvidersByMultipleRow{
				ID:                 sp.ID,
				ProviderName:       sp.ProviderName,
				MinorVersion:       sp.MinorVersion,
				IsLatest:           sp.IsLatest,
				DisplayName:        sp.DisplayName,
				Provider:           sp.Provider,
				Description:        sp.Description,
				Hosting:            sp.Hosting,
				OutboundTemplate:   sp.OutboundTemplate,
				DefaultUrl:         sp.DefaultUrl,
				Auth:               sp.Auth,
				Links:              sp.Links,
				CertificationLevel: sp.CertificationLevel,
				CertificationSince: sp.CertificationSince,
				HasIcon:            sp.HasIcon,
				ModelCount:         sp.ModelCount,
				CreatedAt:          sp.CreatedAt,
				UpdatedAt:          sp.UpdatedAt,
			})
			if err != nil {
				return nil, 0, err
			}
			providers = append(providers, p)
		}
		if len(sqlcProviders) > 0 {
			total = int(sqlcProviders[0].TotalCount)
		}
	} else if filters.Search == "" {
		// Filtered by hosting types/outbound templates only - use optimized combined query
		sqlcProviders, err := q.ListProvidersFilteredWithCount(ctx, sqlc.ListProvidersFilteredWithCountParams{
			Column1: filters.HostingTypes,
			Column2: filters.OutboundTemplates,
			Limit:   limit,
			Offset:  offset,
		})
		if err != nil {
			return nil, 0, errs.NewDatabaseError("failed to list providers", map[string]any{"error": err.Error()})
		}
		providers = make([]*ProviderVersion, 0, len(sqlcProviders))
		for _, sp := range sqlcProviders {
			p, err := filterRowToProviderVersion(sqlc.FilterProvidersByMultipleRow{
				ID:                 sp.ID,
				ProviderName:       sp.ProviderName,
				MinorVersion:       sp.MinorVersion,
				IsLatest:           sp.IsLatest,
				DisplayName:        sp.DisplayName,
				Provider:           sp.Provider,
				Description:        sp.Description,
				Hosting:            sp.Hosting,
				OutboundTemplate:   sp.OutboundTemplate,
				DefaultUrl:         sp.DefaultUrl,
				Auth:               sp.Auth,
				Links:              sp.Links,
				CertificationLevel: sp.CertificationLevel,
				CertificationSince: sp.CertificationSince,
				HasIcon:            sp.HasIcon,
				ModelCount:         sp.ModelCount,
				CreatedAt:          sp.CreatedAt,
				UpdatedAt:          sp.UpdatedAt,
			})
			if err != nil {
				return nil, 0, err
			}
			providers = append(providers, p)
		}
		if len(sqlcProviders) > 0 {
			total = int(sqlcProviders[0].TotalCount)
		}
	} else {
		// Search case - use complex query with full-text search
		search := preprocessSearch(filters.Search)
		sqlcProviders, err := q.FilterProvidersByMultiple(ctx, sqlc.FilterProvidersByMultipleParams{
			ToTsquery: search,
			Column2:   filters.HostingTypes,
			Column3:   filters.OutboundTemplates,
			Limit:     limit,
			Offset:    offset,
		})
		if err != nil {
			return nil, 0, errs.NewDatabaseError("failed to list providers", map[string]any{"error": err.Error()})
		}
		providers = make([]*ProviderVersion, 0, len(sqlcProviders))
		for _, sp := range sqlcProviders {
			p, err := filterRowToProviderVersion(sp)
			if err != nil {
				return nil, 0, err
			}
			providers = append(providers, p)
		}
		if len(sqlcProviders) > 0 {
			total = int(sqlcProviders[0].TotalCount)
		}
	}

	return providers, total, nil
}

// Metadata operations

func (r *SQLCRepository) GetDistinctHostingTypes(ctx context.Context) ([]string, error) {
	q := r.queries
	hostingTypes, err := q.GetDistinctHostingTypes(ctx)
	if err != nil {
		return nil, errs.NewDatabaseError("failed to get distinct hosting types", map[string]any{"error": err.Error()})
	}

	return hostingTypes, nil
}

func (r *SQLCRepository) GetDistinctOutboundTemplates(ctx context.Context) ([]string, error) {
	q := r.queries
	outboundTemplates, err := q.GetDistinctOutboundTemplates(ctx)
	if err != nil {
		return nil, errs.NewDatabaseError("failed to get distinct outbound templates", map[string]any{"error": err.Error()})
	}

	return outboundTemplates, nil
}

// ProviderVersion operations

func (r *SQLCRepository) GetProviderVersion(ctx context.Context, name string, version string) (*ProviderVersion, error) {
	q := r.queries
	spv, err := q.GetProviderVersion(ctx, sqlc.GetProviderVersionParams{
		ProviderName: name,
		MinorVersion: version,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errs.NewNotFoundError(errs.CodeProviderVersionNotFound, "Provider version not found", map[string]any{"providerName": name, "version": version})
		}
		return nil, errs.NewDatabaseError("failed to get provider version", map[string]any{"error": err.Error()})
	}
	pv, err := rowToProviderVersion(spv)
	if err != nil {
		return nil, err
	}
	return pv, nil
}

func (r *SQLCRepository) GetProviderDefinition(ctx context.Context, name string, version string) (string, error) {
	q := r.queries
	definitionYAML, err := q.GetProviderDefinition(ctx, sqlc.GetProviderDefinitionParams{
		ProviderName:       name,
		MinorVersionString: pgtype.Text{String: version, Valid: true},
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return "", errs.NewNotFoundError(errs.CodeProviderVersionNotFound, "Provider version not found", map[string]any{"providerName": name, "version": version})
		}
		return "", errs.NewDatabaseError("failed to get provider definition", map[string]any{"error": err.Error()})
	}
	return definitionYAML, nil
}

func (r *SQLCRepository) GetProviderGatewayTemplate(ctx context.Context, name string, version string) (string, error) {
	q := r.queries
	gatewayTemplateYAML, err := q.GetProviderGatewayTemplate(ctx, sqlc.GetProviderGatewayTemplateParams{
		ProviderName:       name,
		MinorVersionString: pgtype.Text{String: version, Valid: true},
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return "", errs.NewNotFoundError(errs.CodeProviderVersionNotFound, "Provider version not found", map[string]any{"providerName": name, "version": version})
		}
		return "", errs.NewDatabaseError("failed to get provider gateway template", map[string]any{"error": err.Error()})
	}
	return gatewayTemplateYAML, nil
}

func (r *SQLCRepository) GetProviderPlatformTemplate(ctx context.Context, name string, version string) ([]byte, error) {
	q := r.queries
	platformTemplate, err := q.GetProviderPlatformTemplate(ctx, sqlc.GetProviderPlatformTemplateParams{
		ProviderName:       name,
		MinorVersionString: pgtype.Text{String: version, Valid: true},
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errs.NewNotFoundError(errs.CodeProviderVersionNotFound, "Provider version not found", map[string]any{"providerName": name, "version": version})
		}
		return nil, errs.NewDatabaseError("failed to get provider platform template", map[string]any{"error": err.Error()})
	}

	// Check if platform_template is null or empty
	if len(platformTemplate) == 0 {
		return nil, errs.NewNotFoundError(errs.CodeProviderTemplateNotFound, "Provider template not found", map[string]any{"providerName": name, "version": version})
	}

	return platformTemplate, nil
}

// GetProviderIcon retrieves only the icon for a provider version (optimized query)
func (r *SQLCRepository) GetProviderIcon(ctx context.Context, name string, version string) ([]byte, error) {
	q := r.queries
	icon, err := q.GetProviderIcon(ctx, sqlc.GetProviderIconParams{
		ProviderName: name,
		MinorVersion: version,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errs.NewNotFoundError(errs.CodeProviderVersionNotFound, "Provider version not found", map[string]any{"providerName": name, "version": version})
		}
		return nil, errs.NewDatabaseError("failed to get provider icon", map[string]any{"error": err.Error()})
	}

	// Check if icon is null or empty
	if len(icon) == 0 {
		return nil, errs.NewNotFoundError(errs.CodeProviderIconNotFound, "Provider icon not found", map[string]any{"providerName": name, "version": version})
	}

	return icon, nil
}

func (r *SQLCRepository) ListProviderVersions(ctx context.Context, name string, offset, limit int) ([]*ProviderVersion, error) {
	q := r.queries
	offset32 := int32(offset)
	limit32 := int32(limit)

	spvs, err := q.ListProviderVersions(ctx, sqlc.ListProviderVersionsParams{
		ProviderName: name,
		Limit:        limit32,
		Offset:       offset32,
	})

	if err != nil {
		return nil, errs.NewDatabaseError("failed to list provider versions", map[string]any{"error": err.Error()})
	}

	versions := make([]*ProviderVersion, 0, len(spvs))
	for _, spv := range spvs {
		pv, err := listRowToProviderVersion(spv)
		if err != nil {
			return nil, err
		}
		versions = append(versions, pv)
	}

	return versions, nil
}

func (r *SQLCRepository) CountProviderVersions(ctx context.Context, name string) (int, error) {
	q := r.queries
	count, err := q.CountProviderVersions(ctx, name)
	if err != nil {
		return 0, errs.NewDatabaseError("failed to count provider versions", map[string]any{"error": err.Error()})
	}
	return int(count), nil
}

func (r *SQLCRepository) GetLatestProviderVersion(ctx context.Context, name string) (*ProviderVersion, error) {
	q := r.queries
	spv, err := q.GetLatestProviderVersion(ctx, name)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errs.NewNotFoundError(errs.CodeProviderVersionNotFound, "No versions found for provider", map[string]any{"providerName": name})
		}
		return nil, errs.NewDatabaseError("failed to get latest provider version", map[string]any{"error": err.Error()})
	}
	pv, err := latestRowToProviderVersion(spv)
	if err != nil {
		return nil, err
	}
	return pv, nil
}

// determineIsLatestInTransaction determines if a version should be latest within a transaction
func (r *SQLCRepository) determineIsLatestInTransaction(ctx context.Context, q *sqlc.Queries, providerName, newVersion string) (bool, error) {
	// Get the current latest version within this transaction
	currentLatest, err := q.GetLatestProviderVersion(ctx, providerName)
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

// UpsertProviderMinorVersion upserts a provider minor version with all fields including checksums
func (r *SQLCRepository) UpsertProviderMinorVersion(ctx context.Context, version *ProviderMinorVersion) (*ProviderMinorVersion, error) {
	// Use transaction to ensure atomicity
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, errs.NewDatabaseError("failed to start transaction", map[string]any{"error": err.Error()})
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Call the transaction-aware version
	result, err := r.UpsertProviderMinorVersionTx(ctx, tx, version)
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
func (r *SQLCRepository) CreatePatchVersion(ctx context.Context, patchVersion *ProviderPatchVersion) (*ProviderPatchVersion, error) {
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
	row, err := r.queries.InsertProviderPatchVersion(ctx, sqlc.InsertProviderPatchVersionParams{
		ProviderName:        patchVersion.ProviderName,
		Version:             patchVersion.Version,
		DefinitionYaml:      patchVersion.DefinitionYAML,
		GatewayTemplateYaml: patchVersion.GatewayTemplateYAML,
		PlatformTemplate:    patchVersion.PlatformTemplate,
		ReleaseDate:         releaseDate,
	})
	if err != nil {
		return nil, errs.NewDatabaseError("failed to create patch version", map[string]any{"error": err.Error()})
	}

	// Convert back to domain model
	result := &ProviderPatchVersion{
		ID:             row.ID,
		ProviderName:   row.ProviderName,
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

// upsertRowToProviderMinorVersion converts UpsertProviderMinorVersionRow to ProviderMinorVersion
func upsertRowToProviderMinorVersion(row sqlc.UpsertProviderMinorVersionRow) (*ProviderMinorVersion, error) {
	description := pgtypeTextToPtr(row.Description)
	modelsChecksum := pgtypeTextToPtr(row.ModelsChecksum)
	metadataChecksum := pgtypeTextToPtr(row.MetadataChecksum)

	return &ProviderMinorVersion{
		ID:           row.ID,
		ProviderName: row.ProviderName,
		Version:      row.MinorVersion,
		IsLatest:     row.IsLatest.Bool,

		// All metadata fields
		DisplayName:      row.DisplayName,
		Provider:         row.Provider,
		Description:      description,
		Hosting:          row.Hosting,
		OutboundTemplate: row.OutboundTemplate,
		HasIcon:          row.HasIcon,

		// Connection details and certification
		DefaultURL:         pgtypeTextToPtr(row.DefaultUrl),
		Auth:               row.Auth,
		Links:              row.Links,
		CertificationLevel: pgtypeTextToPtr(row.CertificationLevel),
		CertificationSince: pgtypeTextToPtr(row.CertificationSince),

		// Models and metadata checksums
		ModelsChecksum:   modelsChecksum,
		MetadataChecksum: metadataChecksum,

		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

// ProviderModel operations

// UpsertProviderModelTx creates or updates a model within an existing transaction
func (r *SQLCRepository) UpsertProviderModelTx(ctx context.Context, tx pgx.Tx, model *ProviderModel) (*ProviderModel, error) {
	q := sqlc.New(tx)

	pricingJSON, err := json.Marshal(model.Pricing)
	if err != nil {
		return nil, errs.NewDatabaseError("failed to marshal model pricing", map[string]any{"error": err.Error()})
	}

	spm, err := q.UpsertProviderModel(ctx, sqlc.UpsertProviderModelParams{
		ProviderMinorVersionID: model.ProviderMinorVersionID,
		ModelName:              model.Name,
		Status:                 model.Status,
		Source:                 ptrToPgtypeText(model.Source),
		CheckedOn:              ptrToPgtypeText(model.CheckedOn),
		DeprecationDate:        ptrToPgtypeText(model.DeprecationDate),
		Successor:              ptrToPgtypeText(model.Successor),
		Pricing:                pricingJSON,
	})
	if err != nil {
		return nil, errs.NewDatabaseError("failed to upsert provider model", map[string]any{"error": err.Error()})
	}
	return &ProviderModel{
		ID:                     spm.ID,
		ProviderMinorVersionID: spm.ProviderMinorVersionID,
		Name:                   spm.ModelName,
		Status:                 spm.Status,
		Source:                 pgtypeTextToPtr(spm.Source),
		CheckedOn:              pgtypeTextToPtr(spm.CheckedOn),
		DeprecationDate:        pgtypeTextToPtr(spm.DeprecationDate),
		Successor:              pgtypeTextToPtr(spm.Successor),
		Pricing:                model.Pricing,
		CreatedAt:              spm.CreatedAt.Time,
		UpdatedAt:              spm.UpdatedAt.Time,
	}, nil
}

// Bulk strategy-based provider retrieval methods

func (r *SQLCRepository) BulkGetProviderVersionsByExact(ctx context.Context, requests []ExactVersionRequest) ([]ResolveProviderVersion, error) {
	if len(requests) == 0 {
		return []ResolveProviderVersion{}, nil
	}

	// Extract provider names and versions
	providerNames := make([]string, len(requests))
	versions := make([]string, len(requests))
	for i, req := range requests {
		providerNames[i] = req.Name
		versions[i] = req.Version
	}

	q := r.queries
	rows, err := q.ResolveProvidersExact(ctx, sqlc.ResolveProvidersExactParams{
		Column1: providerNames,
		Column2: versions,
	})
	if err != nil {
		return nil, errs.NewDatabaseError("failed to resolve providers by exact version", map[string]any{"error": err.Error()})
	}

	// Convert to ResolveProviderVersion
	resolveVersions := make([]ResolveProviderVersion, 0, len(rows))
	for _, row := range rows {
		rpv, err := sqlcToResolveProviderVersionFromExact(row)
		if err != nil {
			return nil, err
		}
		resolveVersions = append(resolveVersions, rpv)
	}

	return resolveVersions, nil
}

func (r *SQLCRepository) BulkGetProviderVersionsByLatestPatch(ctx context.Context, requests []PatchVersionRequest) ([]ResolveProviderVersion, error) {
	if len(requests) == 0 {
		return []ResolveProviderVersion{}, nil
	}

	// Extract provider names and base versions
	providerNames := make([]string, len(requests))
	baseVersions := make([]string, len(requests))
	for i, req := range requests {
		providerNames[i] = req.Name
		baseVersions[i] = fmt.Sprintf("%d.%d", req.MajorVersion, req.MinorVersion)
	}

	q := r.queries
	rows, err := q.ResolveProvidersPatch(ctx, sqlc.ResolveProvidersPatchParams{
		Column1: providerNames,
		Column2: baseVersions,
	})
	if err != nil {
		return nil, errs.NewDatabaseError("failed to resolve providers by latest patch", map[string]any{"error": err.Error()})
	}

	// Convert to ResolveProviderVersion
	resolveVersions := make([]ResolveProviderVersion, 0, len(rows))
	for _, row := range rows {
		rpv, err := sqlcToResolveProviderVersionFromPatch(row)
		if err != nil {
			return nil, err
		}
		resolveVersions = append(resolveVersions, rpv)
	}

	return resolveVersions, nil
}

func (r *SQLCRepository) BulkGetProviderVersionsByLatestMinor(ctx context.Context, requests []MinorVersionRequest) ([]ResolveProviderVersion, error) {
	if len(requests) == 0 {
		return []ResolveProviderVersion{}, nil
	}

	// Extract provider names and base versions
	providerNames := make([]string, len(requests))
	baseVersions := make([]string, len(requests))
	for i, req := range requests {
		providerNames[i] = req.Name
		baseVersions[i] = fmt.Sprintf("%d", req.MajorVersion)
	}

	q := r.queries
	rows, err := q.ResolveProvidersMinor(ctx, sqlc.ResolveProvidersMinorParams{
		Column1: providerNames,
		Column2: baseVersions,
	})
	if err != nil {
		return nil, errs.NewDatabaseError("failed to resolve providers by latest minor", map[string]any{"error": err.Error()})
	}

	// Convert to ResolveProviderVersion
	resolveVersions := make([]ResolveProviderVersion, 0, len(rows))
	for _, row := range rows {
		rpv, err := sqlcToResolveProviderVersionFromMinor(row)
		if err != nil {
			return nil, err
		}
		resolveVersions = append(resolveVersions, rpv)
	}

	return resolveVersions, nil
}

func (r *SQLCRepository) BulkGetProviderVersionsByLatestMajor(ctx context.Context, providerNames []string) ([]ResolveProviderVersion, error) {
	if len(providerNames) == 0 {
		return []ResolveProviderVersion{}, nil
	}

	q := r.queries
	rows, err := q.ResolveProvidersMajor(ctx, providerNames)
	if err != nil {
		return nil, errs.NewDatabaseError("failed to resolve providers by latest major", map[string]any{"error": err.Error()})
	}

	// Convert to ResolveProviderVersion
	resolveVersions := make([]ResolveProviderVersion, 0, len(rows))
	for _, row := range rows {
		rpv, err := sqlcToResolveProviderVersionFromMajor(row)
		if err != nil {
			return nil, err
		}
		resolveVersions = append(resolveVersions, rpv)
	}

	return resolveVersions, nil
}

// New methods for two-table architecture logic

// CheckPatchVersionExists checks if a patch version already exists
func (r *SQLCRepository) CheckPatchVersionExists(ctx context.Context, providerName, patchVersion string) (bool, error) {
	q := r.queries
	exists, err := q.CheckPatchVersionExists(ctx, sqlc.CheckPatchVersionExistsParams{
		ProviderName: providerName,
		Version:      patchVersion,
	})
	if err != nil {
		return false, errs.NewDatabaseError("failed to check patch version existence", map[string]any{
			"error":        err.Error(),
			"providerName": providerName,
			"patchVersion": patchVersion,
		})
	}

	return exists, nil
}

// GetLatestPatchVersionForMinorVersion gets the latest patch version for a specific minor version
func (r *SQLCRepository) GetLatestPatchVersionForMinorVersion(ctx context.Context, providerName, minorVersion string) (*ProviderPatchVersion, error) {
	row, err := r.queries.GetLatestPatchVersionForMinorVersion(ctx, sqlc.GetLatestPatchVersionForMinorVersionParams{
		ProviderName:       providerName,
		MinorVersionString: pgtype.Text{String: minorVersion, Valid: true},
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, errs.NewDatabaseError("failed to get latest patch version for minor version", map[string]any{
			"error":        err.Error(),
			"providerName": providerName,
			"minorVersion": minorVersion,
		})
	}

	// Convert to domain model
	result := &ProviderPatchVersion{
		ID:             row.ID,
		ProviderName:   row.ProviderName,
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
func (r *SQLCRepository) GetPatchVersionDefinition(ctx context.Context, providerName, patchVersion string) (string, error) {
	definition, err := r.queries.GetPatchVersionDefinition(ctx, sqlc.GetPatchVersionDefinitionParams{
		ProviderName: providerName,
		Version:      patchVersion,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return "", errs.NewNotFoundError(errs.CodeProviderVersionNotFound, "patch version definition not found", map[string]any{
				"providerName": providerName,
				"patchVersion": patchVersion,
			})
		}
		return "", errs.NewDatabaseError("failed to get patch version definition", map[string]any{
			"error":        err.Error(),
			"providerName": providerName,
			"patchVersion": patchVersion,
		})
	}

	return definition, nil
}

// DeleteProviderModelsByVersionIDTx removes all models for a specific version within an existing transaction
func (r *SQLCRepository) DeleteProviderModelsByVersionIDTx(ctx context.Context, tx pgx.Tx, versionID int32) error {
	q := sqlc.New(tx)
	return q.DeleteProviderModelsByVersionID(ctx, versionID)
}

// BeginTx starts a new database transaction
func (r *SQLCRepository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.db.Begin(ctx)
}

// UpsertProviderMinorVersionTx upserts a provider minor version within an existing transaction
func (r *SQLCRepository) UpsertProviderMinorVersionTx(ctx context.Context, tx pgx.Tx, version *ProviderMinorVersion) (*ProviderMinorVersion, error) {
	q := sqlc.New(tx)

	// Determine if this version should be latest by comparing with current latest
	isLatest, err := r.determineIsLatestInTransaction(ctx, q, version.ProviderName, version.Version)
	if err != nil {
		return nil, err
	}

	// If this version should be the latest, clear all other latest flags first
	if isLatest {
		err = q.ClearAllLatestVersions(ctx, version.ProviderName)
		if err != nil {
			return nil, errs.NewDatabaseError("failed to clear latest versions", map[string]any{"error": err.Error()})
		}
	}

	// Set the correct is_latest flag for upsert
	version.IsLatest = isLatest
	spv, err := q.UpsertProviderMinorVersion(ctx, sqlc.UpsertProviderMinorVersionParams{
		ProviderName:       version.ProviderName,
		MinorVersion:       version.Version,
		IsLatest:           pgtype.Bool{Bool: version.IsLatest, Valid: true},
		DisplayName:        version.DisplayName,
		Provider:           version.Provider,
		Description:        ptrToPgtypeText(version.Description),
		Hosting:            version.Hosting,
		OutboundTemplate:   version.OutboundTemplate,
		DefaultUrl:         ptrToPgtypeText(version.DefaultURL),
		Auth:               version.Auth,
		Links:              version.Links,
		CertificationLevel: ptrToPgtypeText(version.CertificationLevel),
		CertificationSince: ptrToPgtypeText(version.CertificationSince),
		Icon:               version.Icon,
		ModelsChecksum:     ptrToPgtypeText(version.ModelsChecksum),
		MetadataChecksum:   ptrToPgtypeText(version.MetadataChecksum),
	})

	if err != nil {
		return nil, errs.NewDatabaseError("failed to upsert provider minor version", map[string]any{"error": err.Error()})
	}

	pv, err := upsertRowToProviderMinorVersion(spv)
	if err != nil {
		return nil, err
	}
	return pv, nil
}

// AcquireAdvisoryLock acquires a transaction-scoped advisory lock at provider level
func (r *SQLCRepository) AcquireAdvisoryLock(ctx context.Context, tx pgx.Tx, providerName, version string) error {
	queries := r.queries.WithTx(tx)

	err := queries.AcquireAdvisoryLock(ctx, providerName)
	if err != nil {
		return errs.NewDatabaseError("failed to acquire advisory lock", map[string]any{
			"provider_name": providerName,
			"error":         err.Error(),
		})
	}
	return nil
}
