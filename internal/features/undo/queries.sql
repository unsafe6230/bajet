-- name: GetUndoHead :one
SELECT budget_id, head_node_id, redo_child_id, updated_at, updated_by
FROM undo_heads
WHERE budget_id = sqlc.arg(budget_id);

-- name: UpsertUndoHead :exec
INSERT INTO undo_heads (budget_id, head_node_id, redo_child_id, updated_at, updated_by)
VALUES (sqlc.arg(budget_id), sqlc.narg(head_node_id), sqlc.narg(redo_child_id),
        sqlc.arg(updated_at), sqlc.narg(updated_by))
ON CONFLICT (budget_id) DO UPDATE SET
    head_node_id = excluded.head_node_id,
    redo_child_id = excluded.redo_child_id,
    updated_at = excluded.updated_at,
    updated_by = excluded.updated_by;

-- name: ListUndoNodes :many
SELECT id, public_id, budget_id, parent_id, actor_user_id, action, label_key,
       label_params, target, inverse_patch, forward_patch, schema_version, depth,
       created_at
FROM undo_nodes
WHERE budget_id = sqlc.arg(budget_id)
ORDER BY id ASC;

-- name: GetUndoNodeByPublicID :one
SELECT id, public_id, budget_id, parent_id, actor_user_id, action, label_key,
       label_params, target, inverse_patch, forward_patch, schema_version, depth,
       created_at
FROM undo_nodes
WHERE budget_id = sqlc.arg(budget_id) AND public_id = sqlc.arg(public_id);

-- name: InsertUndoNode :one
INSERT INTO undo_nodes (
    public_id, budget_id, parent_id, actor_user_id, action, label_key,
    label_params, target, inverse_patch, forward_patch, schema_version, depth,
    created_at
) VALUES (
    sqlc.arg(public_id), sqlc.arg(budget_id), sqlc.narg(parent_id),
    sqlc.narg(actor_user_id), sqlc.arg(action), sqlc.arg(label_key),
    sqlc.arg(label_params), sqlc.arg(target), sqlc.arg(inverse_patch),
    sqlc.arg(forward_patch), sqlc.arg(schema_version), sqlc.arg(depth),
    sqlc.arg(created_at)
)
RETURNING id;

-- name: UpdateUndoNodeDepth :exec
UPDATE undo_nodes SET depth = sqlc.arg(depth) WHERE id = sqlc.arg(id);

-- name: DeleteUndoNode :exec
DELETE FROM undo_nodes WHERE id = sqlc.arg(id);

-- name: CountUndoNodes :one
SELECT COUNT(*) FROM undo_nodes WHERE budget_id = sqlc.arg(budget_id);

-- name: MergeUndoNode :exec
UPDATE undo_nodes
SET parent_id = sqlc.narg(parent_id),
    inverse_patch = sqlc.arg(inverse_patch),
    forward_patch = sqlc.arg(forward_patch),
    depth = sqlc.arg(depth)
WHERE id = sqlc.arg(id);
