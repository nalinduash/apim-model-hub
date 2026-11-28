-- name: UpsertPolicyDoc :one
INSERT INTO policy_docs (
    policy_minor_version_id,
    page,
    content_url,
    extracted_text
) VALUES (
    $1, $2, $3, $4
)
ON CONFLICT (policy_minor_version_id, page)
DO UPDATE SET
    content_url = EXCLUDED.content_url,
    extracted_text = EXCLUDED.extracted_text
RETURNING id, policy_minor_version_id, page, content_url, extracted_text, created_at, updated_at;
