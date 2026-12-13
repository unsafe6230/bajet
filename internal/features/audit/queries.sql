-- name: InsertAuditEvent :exec
INSERT INTO audit_events (public_id, budget_id, actor_user_id, device_token_id,
                          action, target, ip, user_agent, detail, created_at)
VALUES (
    sqlc.arg(public_id), sqlc.narg(budget_id), sqlc.narg(actor_user_id),
    sqlc.narg(device_token_id), sqlc.arg(action), sqlc.arg(target),
    sqlc.arg(ip), sqlc.arg(user_agent), sqlc.arg(detail), sqlc.arg(created_at)
);

-- name: ListAuditEvents :many
SELECT e.public_id, e.budget_id, e.actor_user_id, e.device_token_id, e.action,
       e.target, e.ip, e.user_agent, e.detail, e.created_at,
       COALESCE(u.display_name, '') AS actor_name,
       COALESCE(dt.label, dt.name, '') AS device_name
FROM audit_events e
LEFT JOIN users u ON u.id = e.actor_user_id
LEFT JOIN device_tokens dt ON dt.id = e.device_token_id
WHERE e.budget_id = sqlc.arg(budget_id)
  AND (sqlc.narg(action) IS NULL OR e.action = sqlc.narg(action))
ORDER BY e.created_at DESC, e.id DESC
LIMIT sqlc.arg(limit) OFFSET sqlc.arg(offset);

-- name: CountAuditEvents :one
SELECT COUNT(*) AS total
FROM audit_events e
WHERE e.budget_id = sqlc.arg(budget_id)
  AND (sqlc.narg(action) IS NULL OR e.action = sqlc.narg(action));

-- name: DefaultBudgetID :one
SELECT b.id
FROM budgets b
JOIN budget_members m ON m.budget_id = b.id
WHERE m.user_id = sqlc.arg(user_id)
ORDER BY b.id
LIMIT 1;
