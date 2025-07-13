-- name: CreateUsers :one
INSERT INTO users (sso_id) VALUES($1) returning *;
-- name: GetUsersBySSOID :one
select * from users where sso_id =$1;
-- name: UpdateUser :one
UPDATE users
SET
    status = COALESCE(sqlc.narg('status'), status),
    wallet_id = COALESCE(sqlc.narg('wallet_id'), wallet_id),
    PG_Receivable_wallet_id= COALESCE(sqlc.narg('PG_Receivable_wallet_id'), PG_Receivable_wallet_id),
    updated_at = now()
WHERE
    sso_id = $1
    AND deleted_at IS NULL
RETURNING *;