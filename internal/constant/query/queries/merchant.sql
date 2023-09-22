-- name: CreateMerchant :one
INSERT INTO "merchants" (
        "name",
        "email",
        "phone_number",
        "address",
        "merchant_name",
        "license_document",
        "license_number",
        "tin_number",
        "secret",
        "logo",
        "recurring",
        "detail",
        "return_url",
        "callback_url",
        "wallet_id"
    )
VALUES (
        $1,
        $2,
        $3,
        $4,
        $5,
        $6,
        $7,
        $8,
        $9,
        $10,
        $11,
        $12,
        $13,
        $14,
        $15
    )
RETURNING "id",
    "name",
    "status",
    "email",
    "phone_number",
    "address",
    "merchant_name",
    "license_document",
    "license_number",
    "tin_number",
    "secret",
    "logo",
    "recurring",
    "detail",
    "return_url",
    "callback_url",
    "created_at",
    "updated_at",
    "wallet_id";
-- name: GetMerchantBYLicense :one
SELECT COUNT(license_number) AS count
FROM merchants
WHERE license_number = $1;
-- name: GetMerchantByID :one
select "id",
    "name",
    "status",
    "email",
    "phone_number",
    "address",
    "merchant_name",
    "license_document",
    "license_number",
    "tin_number",
    "secret",
    "logo",
    "recurring",
    "detail",
    "return_url",
    "callback_url",
    "created_at",
    "updated_at",
    "wallet_id"
from merchants
where id = $1
    and deleted_at is null;
-- name: UpdateMerchant :one
update merchants
set "name" = COALESCE(sqlc.narg('name'), name),
    "status" = COALESCE(sqlc.narg('status'), status),
    "email" = COALESCE(sqlc.narg('email'), email),
    "phone_number" = COALESCE(sqlc.narg('phone_number'), phone_number),
    "address" = COALESCE(sqlc.narg('address'), address),
    "merchant_name" = COALESCE(sqlc.narg('merchant_name'), merchant_name),
    "license_document" = COALESCE(sqlc.narg('license_document'), license_document),
    "logo" = COALESCE(sqlc.narg('logo'), logo),
    "recurring" = COALESCE(sqlc.narg('recurring'), recurring),
    "detail" = COALESCE(sqlc.narg('detail'), detail),
    "wallet_id" = COALESCE(sqlc.narg('wallet_id'), wallet_id),
    "return_url" = COALESCE(sqlc.narg('return_url'), return_url),
    "callback_url" = COALESCE(sqlc.narg('callback_url'), callback_url),
    "updated_at" = now()
where id = $1
    and deleted_at is null
RETURNING "id",
    "name",
    "status",
    "email",
    "phone_number",
    "address",
    "merchant_name",
    "license_document",
    "license_number",
    "tin_number",
    "logo",
    "recurring",
    "detail",
    "return_url",
    "callback_url",
    "created_at",
    "updated_at",
    "wallet_id";
-- name: GetMerchantByPriceID :one
select "m"."id",
    "m"."name",
    "m"."status",
    "m"."email",
    "m"."phone_number",
    "m"."address",
    "m"."merchant_name",
    "m"."license_document",
    "m"."license_number",
    "m"."tin_number",
    "m"."secret",
    "m"."logo",
    "m"."recurring",
    "m"."detail",
    "m"."return_url",
    "m"."callback_url",
    "m"."created_at",
    "m"."updated_at",
    "m"."wallet_id"
from merchants m
    JOIN products p on p.merchant_id = m.id
    JOIN prices pr on pr.product_id = p.id
where pr.id = $1
    and m.deleted_at is null;