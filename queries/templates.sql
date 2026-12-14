-- name: GetTemplates :many
SELECT id, title, created_at
FROM templates
WHERE author_id=sqlc.arg(author_id)
ORDER BY created_at;

-- name: GetSectionsByTemplateId :many
SELECT id, title, color, template_id
FROM templates_sections
WHERE template_id=ANY(sqlc.arg(template_id)::uuid[]);

-- name: DeleteTemplate :execrows
DELETE FROM templates
WHERE id=sqlc.arg(id) AND author_id=sqlc.arg(author_id);