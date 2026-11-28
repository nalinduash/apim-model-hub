-- All Model queries - models of each provider's latest minor version

-- =============================================================================
-- MODEL LISTING QUERIES (all model listing operations)
-- =============================================================================

-- name: ListModels :many
-- sort_key is one of the service's sort keys, bound as a parameter and never
-- written into the SQL. A model without the sort field sorts last in either
-- order; ties, and the name sort, order by model name then provider name.
SELECT pm.id, pmv.provider_name, pm.model_name, pm.status, pm.source, pm.checked_on,
       pm.deprecation_date, pm.successor, pm.pricing, pm.created_at, pm.updated_at,
       COUNT(*) OVER() AS total_count
FROM provider_models pm
JOIN provider_minor_version pmv ON pmv.id = pm.provider_minor_version_id
WHERE pmv.is_latest = TRUE
  AND (sqlc.arg(provider_name)::TEXT = '' OR pmv.provider_name = sqlc.arg(provider_name)::TEXT)
  AND (sqlc.arg(status)::TEXT = '' OR pm.status = sqlc.arg(status)::TEXT)
  AND (sqlc.arg(search)::TEXT = '' OR strpos(lower(pm.model_name), lower(sqlc.arg(search)::TEXT)) > 0)
ORDER BY
    CASE WHEN sqlc.arg(sort_key)::TEXT = 'inputCost' AND NOT sqlc.arg(descending)::BOOLEAN THEN pm.input_cost_per_token END ASC NULLS LAST,
    CASE WHEN sqlc.arg(sort_key)::TEXT = 'inputCost' AND sqlc.arg(descending)::BOOLEAN THEN pm.input_cost_per_token END DESC NULLS LAST,
    CASE WHEN sqlc.arg(sort_key)::TEXT = 'outputCost' AND NOT sqlc.arg(descending)::BOOLEAN THEN pm.output_cost_per_token END ASC NULLS LAST,
    CASE WHEN sqlc.arg(sort_key)::TEXT = 'outputCost' AND sqlc.arg(descending)::BOOLEAN THEN pm.output_cost_per_token END DESC NULLS LAST,
    CASE WHEN sqlc.arg(sort_key)::TEXT = 'contextWindow' AND NOT sqlc.arg(descending)::BOOLEAN THEN pm.max_input_tokens END ASC NULLS LAST,
    CASE WHEN sqlc.arg(sort_key)::TEXT = 'contextWindow' AND sqlc.arg(descending)::BOOLEAN THEN pm.max_input_tokens END DESC NULLS LAST,
    (CASE WHEN sqlc.arg(sort_key)::TEXT = 'name' AND sqlc.arg(descending)::BOOLEAN THEN pm.model_name END) COLLATE "C" DESC,
    (CASE WHEN sqlc.arg(sort_key)::TEXT = 'name' AND sqlc.arg(descending)::BOOLEAN THEN pmv.provider_name END) COLLATE "C" DESC,
    pm.model_name COLLATE "C" ASC,
    pmv.provider_name COLLATE "C" ASC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: GetModel :one
SELECT pm.id, pmv.provider_name, pm.model_name, pm.status, pm.source, pm.checked_on,
       pm.deprecation_date, pm.successor, pm.pricing, pm.created_at, pm.updated_at
FROM provider_models pm
JOIN provider_minor_version pmv ON pmv.id = pm.provider_minor_version_id
WHERE pmv.is_latest = TRUE
  AND pmv.provider_name = $1
  AND pm.model_name = $2;

-- =============================================================================
-- PRICING QUERIES (the gateway's model_prices.json)
-- =============================================================================

-- name: ListPricing :many
SELECT pm.model_name, pm.pricing
FROM provider_models pm
JOIN provider_minor_version pmv ON pmv.id = pm.provider_minor_version_id
WHERE pmv.is_latest = TRUE
ORDER BY pm.model_name COLLATE "C", pmv.provider_name COLLATE "C";
