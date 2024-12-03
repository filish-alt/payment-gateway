-- name: GetcurrenciesByID :one
SELECT "id","name","code","status","created_at","updated_at"
from currencies where "id"=$1 and deleted_at IS NULL;

-- name: GetcurrenciesByCode :one
SELECT "id","name","code","status","created_at","updated_at"
from currencies where "code"=$1 and deleted_at IS NULL;