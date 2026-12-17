-- name: ListLanguages :many
SELECT id, code, label FROM pvo.language ORDER BY code;

-- name: GetRevisionHead :one
SELECT revision_id FROM pvo.revision_head WHERE subject_id = $1;
