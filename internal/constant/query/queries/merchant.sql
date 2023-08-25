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
    "callback_url"
    )
VALUES ($1, $2, $3, $4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14) 
RETURNING 
    "id",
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
    "updated_at";

-- name: GetMerchantBYLicense :one
SELECT COUNT(license_number) AS count
FROM merchants
WHERE license_number = $1;

-- name: GetMerchantByID :one
select   "id",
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
    "updated_at"
 from merchants where id=$1 and deleted_at is null;