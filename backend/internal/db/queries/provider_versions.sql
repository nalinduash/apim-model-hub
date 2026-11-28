-- All ProviderVersion queries - two table architecture

-- =============================================================================
-- BASIC PROVIDER MINOR VERSION OPERATIONS (for non-resolution logic)
-- =============================================================================

-- name: GetProviderVersion :one
SELECT id, provider_name, minor_version, is_latest, display_name, provider, description,
       categories, logo_path, banner_path,
       docs_checksum, metadata_checksum, doc_version,
       created_at, updated_at
FROM provider_minor_version
WHERE provider_name = $1 AND minor_version = $2;

-- name: AcquireAdvisoryLock :exec
-- Acquire transaction-scoped advisory lock at provider level
SELECT pg_advisory_xact_lock(hashtext($1));

-- name: GetCurrentDocVersion :one
-- Get only the doc_version for cleanup operations
SELECT doc_version FROM provider_minor_version
WHERE provider_name = $1 AND minor_version = $2;

-- name: GetProviderDefinition :one
SELECT ppv.definition_yaml
FROM provider_patch_version ppv
WHERE ppv.provider_name = $1 
  AND ppv.minor_version_string = $2
ORDER BY ppv.patch_version DESC
LIMIT 1;

-- name: GetDocsIndex :one
SELECT docs_index, doc_version
FROM provider_minor_version
WHERE provider_name = $1 AND minor_version = $2;

-- name: GetLatestProviderVersion :one
SELECT id, provider_name, minor_version, is_latest, display_name, provider, description,
       categories, logo_path, banner_path,
       docs_checksum, metadata_checksum, doc_version,
       created_at, updated_at
FROM provider_minor_version
WHERE provider_name = $1 AND is_latest = TRUE;

-- =============================================================================
-- PROVIDER LISTING QUERIES (all provider listing operations)
-- =============================================================================

-- name: ListProviderVersions :many
SELECT id, provider_name, minor_version, is_latest, display_name, provider, description,
       categories, logo_path, banner_path,
       docs_checksum, metadata_checksum, doc_version,
       created_at, updated_at
FROM provider_minor_version
WHERE provider_name = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountProviderVersions :one
SELECT COUNT(*) FROM provider_minor_version
WHERE provider_name = $1;

-- name: FilterProvidersByMultiple :many
WITH search_context AS (
    SELECT
        to_tsquery('english', $1) as query,
        $1::text = '' as no_search
),
scored AS (
    SELECT
        pmv.id, pmv.provider_name, pmv.minor_version, pmv.is_latest, pmv.display_name,
        pmv.provider, pmv.description, pmv.categories, pmv.logo_path, pmv.banner_path,
        pmv.doc_version, pmv.created_at, pmv.updated_at,
        CASE
            WHEN sc.no_search THEN 1.0
            ELSE (
                ts_rank(pmv.display_name_tsvector, sc.query) * 2.0 +
                ts_rank(pmv.description_tsvector, sc.query) * 1.5 +
                COALESCE((
                    SELECT MAX(ts_rank(pd.content_tsvector, sc.query))
                    FROM provider_docs pd
                    WHERE pd.provider_minor_version_id = pmv.id
                ), 0) * 1.0
            )
        END as search_rank,
        COUNT(*) OVER() as total_count
    FROM provider_minor_version pmv
    CROSS JOIN search_context sc
    WHERE pmv.is_latest = TRUE
      AND (sc.no_search OR
           pmv.display_name_tsvector @@ sc.query OR
           pmv.description_tsvector @@ sc.query OR
           EXISTS (SELECT 1 FROM provider_docs pd
                   WHERE pd.provider_minor_version_id = pmv.id
                     AND pd.content_tsvector @@ sc.query))
      AND ($2::text[] IS NULL OR pmv.categories ?| $2::text[])
      AND ($3::text[] IS NULL OR pmv.provider = ANY($3::text[]))
)
SELECT
    id, provider_name, minor_version, is_latest, display_name, provider, description,
    categories, logo_path, banner_path, doc_version, created_at, updated_at, total_count
FROM scored
ORDER BY
    search_rank DESC,
    display_name ASC
LIMIT $4 OFFSET $5;

-- name: ListProvidersSimpleWithCount :many
WITH provider_counts AS (
    SELECT COUNT(*) as total_count
    FROM provider_minor_version
    WHERE is_latest = TRUE
)
SELECT pmv.id, pmv.provider_name, pmv.minor_version, pmv.is_latest, pmv.display_name,
       pmv.provider, pmv.description, pmv.categories, pmv.logo_path, pmv.banner_path,
       pmv.doc_version, pmv.created_at, pmv.updated_at, pc.total_count
FROM provider_minor_version pmv
CROSS JOIN provider_counts pc
WHERE pmv.is_latest = TRUE
ORDER BY display_name ASC
LIMIT $1 OFFSET $2;

-- name: ListProvidersFilteredWithCount :many
WITH filtered_providers AS (
    SELECT provider_name
    FROM provider_minor_version
    WHERE is_latest = TRUE
      AND ($1::text[] IS NULL OR categories ?| $1::text[])
      AND ($2::text[] IS NULL OR provider = ANY($2::text[]))
),
provider_counts AS (
    SELECT COUNT(*) as total_count FROM filtered_providers
)
SELECT pmv.id, pmv.provider_name, pmv.minor_version, pmv.is_latest, pmv.display_name,
       pmv.provider, pmv.description, pmv.categories, pmv.logo_path, pmv.banner_path,
       pmv.doc_version, pmv.created_at, pmv.updated_at, pc.total_count
FROM provider_minor_version pmv
CROSS JOIN provider_counts pc
WHERE pmv.is_latest = TRUE
  AND ($1::text[] IS NULL OR pmv.categories ?| $1::text[])
  AND ($2::text[] IS NULL OR pmv.provider = ANY($2::text[]))
ORDER BY display_name ASC
LIMIT $3 OFFSET $4;

-- =============================================================================
-- METADATA OPERATIONS (using minor versions only)
-- =============================================================================

-- name: GetDistinctCategories :many
SELECT DISTINCT jsonb_array_elements_text(categories) as category
FROM provider_minor_version
WHERE categories IS NOT NULL 
  AND jsonb_typeof(categories) = 'array' 
  AND jsonb_array_length(categories) > 0
ORDER BY category;

-- name: GetDistinctProviders :many
SELECT DISTINCT provider
FROM provider_minor_version
WHERE provider IS NOT NULL 
  AND provider != ''
ORDER BY provider;

-- =============================================================================
-- PROVIDER VERSION MANAGEMENT (two-table operations)
-- =============================================================================

-- name: ClearAllLatestVersions :exec
-- Set all versions of a provider to is_latest = FALSE
UPDATE provider_minor_version 
SET is_latest = FALSE 
WHERE provider_name = $1;

-- name: UpsertProviderMinorVersion :one
INSERT INTO provider_minor_version (
    provider_name,
    minor_version,
    is_latest,
    display_name,
    provider,
    description,
    categories,
    logo_path,
    banner_path,
    docs_checksum,
    metadata_checksum,
    docs_index,
    doc_version
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
)
ON CONFLICT (provider_name, minor_version)
DO UPDATE SET
    is_latest = EXCLUDED.is_latest,
    -- Only update fields that are provided (not NULL)
    display_name = CASE WHEN EXCLUDED.display_name IS NOT NULL THEN EXCLUDED.display_name ELSE provider_minor_version.display_name END,
    provider = CASE WHEN EXCLUDED.provider IS NOT NULL THEN EXCLUDED.provider ELSE provider_minor_version.provider END,
    description = CASE WHEN EXCLUDED.description IS NOT NULL THEN EXCLUDED.description ELSE provider_minor_version.description END,
    categories = CASE WHEN EXCLUDED.categories IS NOT NULL THEN EXCLUDED.categories ELSE provider_minor_version.categories END,
    logo_path = CASE WHEN EXCLUDED.logo_path IS NOT NULL THEN EXCLUDED.logo_path ELSE provider_minor_version.logo_path END,
    banner_path = CASE WHEN EXCLUDED.banner_path IS NOT NULL THEN EXCLUDED.banner_path ELSE provider_minor_version.banner_path END,
    docs_checksum = CASE WHEN EXCLUDED.docs_checksum IS NOT NULL THEN EXCLUDED.docs_checksum ELSE provider_minor_version.docs_checksum END,
    metadata_checksum = CASE WHEN EXCLUDED.metadata_checksum IS NOT NULL THEN EXCLUDED.metadata_checksum ELSE provider_minor_version.metadata_checksum END,
    docs_index = CASE WHEN EXCLUDED.docs_index IS NOT NULL THEN EXCLUDED.docs_index ELSE provider_minor_version.docs_index END,
    doc_version = CASE WHEN EXCLUDED.doc_version IS NOT NULL THEN EXCLUDED.doc_version ELSE provider_minor_version.doc_version END,
    updated_at = NOW()
RETURNING id, provider_name, minor_version, is_latest, display_name, provider, description,
         categories, logo_path, banner_path,
         docs_checksum, metadata_checksum, docs_index, doc_version,
         created_at, updated_at;

-- name: InsertProviderPatchVersion :one
INSERT INTO provider_patch_version (
    provider_name,
    version,
    definition_yaml,
    release_date
) VALUES (
    $1, $2, $3, $4
)
RETURNING id, provider_name, version, definition_yaml, release_date, major_version,
         minor_version, patch_version, created_at, updated_at;

-- name: CheckPatchVersionExists :one
SELECT EXISTS(
    SELECT 1 FROM provider_patch_version
    WHERE provider_name = $1 AND version = $2
) AS exists;

-- name: GetLatestPatchVersionForMinorVersion :one
SELECT id, provider_name, version, definition_yaml, release_date,
       major_version, minor_version, patch_version, minor_version_string,
       created_at, updated_at
FROM provider_patch_version
WHERE provider_name = $1 AND minor_version_string = $2
ORDER BY patch_version DESC
LIMIT 1;

-- name: GetPatchVersionDefinition :one
SELECT definition_yaml
FROM provider_patch_version
WHERE provider_name = $1 AND version = $2;

-- =============================================================================
-- BULK PROVIDER RESOLUTION QUERIES (using patch versions only)
-- =============================================================================

-- name: ResolveProvidersExact :many
WITH input_pairs AS (
    SELECT 
        provider_names.name as provider_name,
        versions.version as requested_version
    FROM unnest($1::text[]) WITH ORDINALITY AS provider_names(name, ord)
    JOIN unnest($2::text[]) WITH ORDINALITY AS versions(version, ord) USING (ord)
    WHERE versions.version ~ '^\d+\.\d+\.\d+$'
)
SELECT 
    ip.provider_name,
    ppv.version
FROM input_pairs ip
JOIN provider_patch_version ppv ON ppv.provider_name = ip.provider_name
                              AND ppv.version = ip.requested_version;

-- name: ResolveProvidersPatch :many
WITH validated_input AS (
    SELECT 
        provider_names.name as provider_name,
        versions.version as base_version,
        split_part(versions.version, '.', 1)::INT as target_major,
        split_part(versions.version, '.', 2)::INT as target_minor
    FROM unnest($1::text[]) WITH ORDINALITY AS provider_names(name, ord)
    JOIN unnest($2::text[]) WITH ORDINALITY AS versions(version, ord) USING (ord)
    WHERE versions.version ~ '^\d+\.\d+$'
)
SELECT DISTINCT ON (vi.provider_name)
    vi.provider_name,
    ppv.version
FROM validated_input vi
JOIN provider_patch_version ppv ON ppv.provider_name = vi.provider_name
WHERE ppv.major_version = vi.target_major
  AND ppv.minor_version = vi.target_minor
ORDER BY vi.provider_name, ppv.patch_version DESC;

-- name: ResolveProvidersMinor :many
WITH validated_input AS (
    SELECT 
        provider_names.name as provider_name,
        versions.version as base_version,
        split_part(versions.version, '.', 1)::INT as target_major
    FROM unnest($1::text[]) WITH ORDINALITY AS provider_names(name, ord)
    JOIN unnest($2::text[]) WITH ORDINALITY AS versions(version, ord) USING (ord)
    WHERE versions.version ~ '^\d+$'
)
SELECT DISTINCT ON (vi.provider_name)
    vi.provider_name,
    ppv.version
FROM validated_input vi
JOIN provider_patch_version ppv ON ppv.provider_name = vi.provider_name
WHERE ppv.major_version = vi.target_major
ORDER BY vi.provider_name, ppv.minor_version DESC, ppv.patch_version DESC;

-- name: ResolveProvidersMajor :many
SELECT DISTINCT ON (ppv.provider_name)
    ppv.provider_name,
    ppv.version
FROM provider_patch_version ppv
WHERE ppv.provider_name = ANY($1::text[])
ORDER BY ppv.provider_name, ppv.major_version DESC, ppv.minor_version DESC, ppv.patch_version DESC;

-- =============================================================================
-- DELETE OPERATIONS (for rollback functionality)
-- =============================================================================

-- name: DeleteProviderDocsByVersionID :exec
DELETE FROM provider_docs
WHERE provider_minor_version_id = $1;


