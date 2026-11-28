-- All PolicyVersion queries - two table architecture

-- =============================================================================
-- BASIC POLICY MINOR VERSION OPERATIONS (for non-resolution logic)
-- =============================================================================

-- name: GetPolicyVersion :one
SELECT id, policy_name, minor_version, is_latest, display_name, provider, description,
       categories, logo_path, banner_path,
       docs_checksum, metadata_checksum, doc_version,
       created_at, updated_at
FROM policy_minor_version
WHERE policy_name = $1 AND minor_version = $2;

-- name: AcquireAdvisoryLock :exec
-- Acquire transaction-scoped advisory lock at policy level
SELECT pg_advisory_xact_lock(hashtext($1));

-- name: GetCurrentDocVersion :one
-- Get only the doc_version for cleanup operations
SELECT doc_version FROM policy_minor_version
WHERE policy_name = $1 AND minor_version = $2;

-- name: GetPolicyDefinition :one
SELECT ppv.definition_yaml
FROM policy_patch_version ppv
WHERE ppv.policy_name = $1 
  AND ppv.minor_version_string = $2
ORDER BY ppv.patch_version DESC
LIMIT 1;

-- name: GetDocsIndex :one
SELECT docs_index, doc_version
FROM policy_minor_version
WHERE policy_name = $1 AND minor_version = $2;

-- name: GetLatestPolicyVersion :one
SELECT id, policy_name, minor_version, is_latest, display_name, provider, description,
       categories, logo_path, banner_path,
       docs_checksum, metadata_checksum, doc_version,
       created_at, updated_at
FROM policy_minor_version
WHERE policy_name = $1 AND is_latest = TRUE;

-- =============================================================================
-- POLICY LISTING QUERIES (all policy listing operations)
-- =============================================================================

-- name: ListPolicyVersions :many
SELECT id, policy_name, minor_version, is_latest, display_name, provider, description,
       categories, logo_path, banner_path,
       docs_checksum, metadata_checksum, doc_version,
       created_at, updated_at
FROM policy_minor_version
WHERE policy_name = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountPolicyVersions :one
SELECT COUNT(*) FROM policy_minor_version
WHERE policy_name = $1;

-- name: FilterPoliciesByMultiple :many
WITH search_context AS (
    SELECT
        to_tsquery('english', $1) as query,
        $1::text = '' as no_search
),
scored AS (
    SELECT
        pmv.id, pmv.policy_name, pmv.minor_version, pmv.is_latest, pmv.display_name,
        pmv.provider, pmv.description, pmv.categories, pmv.logo_path, pmv.banner_path,
        pmv.doc_version, pmv.created_at, pmv.updated_at,
        CASE
            WHEN sc.no_search THEN 1.0
            ELSE (
                ts_rank(pmv.display_name_tsvector, sc.query) * 2.0 +
                ts_rank(pmv.description_tsvector, sc.query) * 1.5 +
                COALESCE((
                    SELECT MAX(ts_rank(pd.content_tsvector, sc.query))
                    FROM policy_docs pd
                    WHERE pd.policy_minor_version_id = pmv.id
                ), 0) * 1.0
            )
        END as search_rank,
        COUNT(*) OVER() as total_count
    FROM policy_minor_version pmv
    CROSS JOIN search_context sc
    WHERE pmv.is_latest = TRUE
      AND (sc.no_search OR
           pmv.display_name_tsvector @@ sc.query OR
           pmv.description_tsvector @@ sc.query OR
           EXISTS (SELECT 1 FROM policy_docs pd
                   WHERE pd.policy_minor_version_id = pmv.id
                     AND pd.content_tsvector @@ sc.query))
      AND ($2::text[] IS NULL OR pmv.categories ?| $2::text[])
      AND ($3::text[] IS NULL OR pmv.provider = ANY($3::text[]))
)
SELECT
    id, policy_name, minor_version, is_latest, display_name, provider, description,
    categories, logo_path, banner_path, doc_version, created_at, updated_at, total_count
FROM scored
ORDER BY
    search_rank DESC,
    display_name ASC
LIMIT $4 OFFSET $5;

-- name: ListPoliciesSimpleWithCount :many
WITH policy_counts AS (
    SELECT COUNT(*) as total_count
    FROM policy_minor_version
    WHERE is_latest = TRUE
)
SELECT pmv.id, pmv.policy_name, pmv.minor_version, pmv.is_latest, pmv.display_name,
       pmv.provider, pmv.description, pmv.categories, pmv.logo_path, pmv.banner_path,
       pmv.doc_version, pmv.created_at, pmv.updated_at, pc.total_count
FROM policy_minor_version pmv
CROSS JOIN policy_counts pc
WHERE pmv.is_latest = TRUE
ORDER BY display_name ASC
LIMIT $1 OFFSET $2;

-- name: ListPoliciesFilteredWithCount :many
WITH filtered_policies AS (
    SELECT policy_name
    FROM policy_minor_version
    WHERE is_latest = TRUE
      AND ($1::text[] IS NULL OR categories ?| $1::text[])
      AND ($2::text[] IS NULL OR provider = ANY($2::text[]))
),
policy_counts AS (
    SELECT COUNT(*) as total_count FROM filtered_policies
)
SELECT pmv.id, pmv.policy_name, pmv.minor_version, pmv.is_latest, pmv.display_name,
       pmv.provider, pmv.description, pmv.categories, pmv.logo_path, pmv.banner_path,
       pmv.doc_version, pmv.created_at, pmv.updated_at, pc.total_count
FROM policy_minor_version pmv
CROSS JOIN policy_counts pc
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
FROM policy_minor_version
WHERE categories IS NOT NULL 
  AND jsonb_typeof(categories) = 'array' 
  AND jsonb_array_length(categories) > 0
ORDER BY category;

-- name: GetDistinctProviders :many
SELECT DISTINCT provider
FROM policy_minor_version
WHERE provider IS NOT NULL 
  AND provider != ''
ORDER BY provider;

-- =============================================================================
-- POLICY VERSION MANAGEMENT (two-table operations)
-- =============================================================================

-- name: ClearAllLatestVersions :exec
-- Set all versions of a policy to is_latest = FALSE
UPDATE policy_minor_version 
SET is_latest = FALSE 
WHERE policy_name = $1;

-- name: UpsertPolicyMinorVersion :one
INSERT INTO policy_minor_version (
    policy_name,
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
ON CONFLICT (policy_name, minor_version)
DO UPDATE SET
    is_latest = EXCLUDED.is_latest,
    -- Only update fields that are provided (not NULL)
    display_name = CASE WHEN EXCLUDED.display_name IS NOT NULL THEN EXCLUDED.display_name ELSE policy_minor_version.display_name END,
    provider = CASE WHEN EXCLUDED.provider IS NOT NULL THEN EXCLUDED.provider ELSE policy_minor_version.provider END,
    description = CASE WHEN EXCLUDED.description IS NOT NULL THEN EXCLUDED.description ELSE policy_minor_version.description END,
    categories = CASE WHEN EXCLUDED.categories IS NOT NULL THEN EXCLUDED.categories ELSE policy_minor_version.categories END,
    logo_path = CASE WHEN EXCLUDED.logo_path IS NOT NULL THEN EXCLUDED.logo_path ELSE policy_minor_version.logo_path END,
    banner_path = CASE WHEN EXCLUDED.banner_path IS NOT NULL THEN EXCLUDED.banner_path ELSE policy_minor_version.banner_path END,
    docs_checksum = CASE WHEN EXCLUDED.docs_checksum IS NOT NULL THEN EXCLUDED.docs_checksum ELSE policy_minor_version.docs_checksum END,
    metadata_checksum = CASE WHEN EXCLUDED.metadata_checksum IS NOT NULL THEN EXCLUDED.metadata_checksum ELSE policy_minor_version.metadata_checksum END,
    docs_index = CASE WHEN EXCLUDED.docs_index IS NOT NULL THEN EXCLUDED.docs_index ELSE policy_minor_version.docs_index END,
    doc_version = CASE WHEN EXCLUDED.doc_version IS NOT NULL THEN EXCLUDED.doc_version ELSE policy_minor_version.doc_version END,
    updated_at = NOW()
RETURNING id, policy_name, minor_version, is_latest, display_name, provider, description,
         categories, logo_path, banner_path,
         docs_checksum, metadata_checksum, docs_index, doc_version,
         created_at, updated_at;

-- name: InsertPolicyPatchVersion :one
INSERT INTO policy_patch_version (
    policy_name,
    version,
    definition_yaml,
    release_date
) VALUES (
    $1, $2, $3, $4
)
RETURNING id, policy_name, version, definition_yaml, release_date, major_version,
         minor_version, patch_version, created_at, updated_at;

-- name: CheckPatchVersionExists :one
SELECT EXISTS(
    SELECT 1 FROM policy_patch_version
    WHERE policy_name = $1 AND version = $2
) AS exists;

-- name: GetLatestPatchVersionForMinorVersion :one
SELECT id, policy_name, version, definition_yaml, release_date,
       major_version, minor_version, patch_version, minor_version_string,
       created_at, updated_at
FROM policy_patch_version
WHERE policy_name = $1 AND minor_version_string = $2
ORDER BY patch_version DESC
LIMIT 1;

-- name: GetPatchVersionDefinition :one
SELECT definition_yaml
FROM policy_patch_version
WHERE policy_name = $1 AND version = $2;

-- =============================================================================
-- BULK POLICY RESOLUTION QUERIES (using patch versions only)
-- =============================================================================

-- name: ResolvePoliciesExact :many
WITH input_pairs AS (
    SELECT 
        policy_names.name as policy_name,
        versions.version as requested_version
    FROM unnest($1::text[]) WITH ORDINALITY AS policy_names(name, ord)
    JOIN unnest($2::text[]) WITH ORDINALITY AS versions(version, ord) USING (ord)
    WHERE versions.version ~ '^\d+\.\d+\.\d+$'
)
SELECT 
    ip.policy_name,
    ppv.version
FROM input_pairs ip
JOIN policy_patch_version ppv ON ppv.policy_name = ip.policy_name
                              AND ppv.version = ip.requested_version;

-- name: ResolvePoliciesPatch :many
WITH validated_input AS (
    SELECT 
        policy_names.name as policy_name,
        versions.version as base_version,
        split_part(versions.version, '.', 1)::INT as target_major,
        split_part(versions.version, '.', 2)::INT as target_minor
    FROM unnest($1::text[]) WITH ORDINALITY AS policy_names(name, ord)
    JOIN unnest($2::text[]) WITH ORDINALITY AS versions(version, ord) USING (ord)
    WHERE versions.version ~ '^\d+\.\d+$'
)
SELECT DISTINCT ON (vi.policy_name)
    vi.policy_name,
    ppv.version
FROM validated_input vi
JOIN policy_patch_version ppv ON ppv.policy_name = vi.policy_name
WHERE ppv.major_version = vi.target_major
  AND ppv.minor_version = vi.target_minor
ORDER BY vi.policy_name, ppv.patch_version DESC;

-- name: ResolvePoliciesMinor :many
WITH validated_input AS (
    SELECT 
        policy_names.name as policy_name,
        versions.version as base_version,
        split_part(versions.version, '.', 1)::INT as target_major
    FROM unnest($1::text[]) WITH ORDINALITY AS policy_names(name, ord)
    JOIN unnest($2::text[]) WITH ORDINALITY AS versions(version, ord) USING (ord)
    WHERE versions.version ~ '^\d+$'
)
SELECT DISTINCT ON (vi.policy_name)
    vi.policy_name,
    ppv.version
FROM validated_input vi
JOIN policy_patch_version ppv ON ppv.policy_name = vi.policy_name
WHERE ppv.major_version = vi.target_major
ORDER BY vi.policy_name, ppv.minor_version DESC, ppv.patch_version DESC;

-- name: ResolvePoliciesMajor :many
SELECT DISTINCT ON (ppv.policy_name)
    ppv.policy_name,
    ppv.version
FROM policy_patch_version ppv
WHERE ppv.policy_name = ANY($1::text[])
ORDER BY ppv.policy_name, ppv.major_version DESC, ppv.minor_version DESC, ppv.patch_version DESC;

-- =============================================================================
-- DELETE OPERATIONS (for rollback functionality)
-- =============================================================================

-- name: DeletePolicyDocsByVersionID :exec
DELETE FROM policy_docs
WHERE policy_minor_version_id = $1;


