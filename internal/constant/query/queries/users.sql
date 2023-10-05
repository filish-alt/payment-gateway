-- name: CreateUsers :one
INSERT INTO users (sso_id) VALUES($1) returning id,sso_id,status,created_at,updated_at;
-- name: GetUsersBySSOID :one
select id,sso_id,status,created_at,updated_at from users where sso_id =$1;

-- name: CheckIfUserExists :exec
select 1 from users where sso_id =$1;