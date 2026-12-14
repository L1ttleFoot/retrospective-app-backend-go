-- name: GetBoardById :one
SELECT id, title, owner_id, created_at, is_locked
FROM boards
WHERE id=sqlc.arg(id);

-- name: LockBoard :execrows
UPDATE boards
SET is_locked=TRUE
WHERE id=sqlc.arg(id);

-- name: UnlockBoard :execrows
UPDATE boards
SET is_locked=FALSE
WHERE id=sqlc.arg(id);

-- name: GetBoardOwnerId :one
SELECT owner_id
FROM boards
WHERE id=sqlc.arg(id);

-- name: GetBoardsByOwnerId :many
SELECT id, title, owner_id, created_at, is_locked
FROM boards
WHERE owner_id=sqlc.arg(owner_id);

-- name: GetSectionsByBoardId :many
SELECT id, title, color, board_id, created_at
FROM sections
WHERE board_id=sqlc.arg(board_id);

-- name: IsSectionLocked :one
SELECT b.is_locked
FROM boards b
JOIN sections s ON s.board_id = b.id
WHERE s.id=sqlc.arg(section_id);