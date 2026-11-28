-- name: UpsertProviderModel :one
INSERT INTO provider_models (
    provider_minor_version_id,
    model_name,
    status,
    source,
    checked_on,
    deprecation_date,
    successor,
    pricing
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
ON CONFLICT (provider_minor_version_id, model_name)
DO UPDATE SET
    status = EXCLUDED.status,
    source = EXCLUDED.source,
    checked_on = EXCLUDED.checked_on,
    deprecation_date = EXCLUDED.deprecation_date,
    successor = EXCLUDED.successor,
    pricing = EXCLUDED.pricing
RETURNING id, provider_minor_version_id, model_name, status, source, checked_on, deprecation_date, successor, pricing, created_at, updated_at;
