-- name: AddProductToPaymentLink :exec
INSERT INTO payment_link_products (
 payment_link_id, product_id,merchant_quantity,
  allow_customer_quantity, min_quantity, max_quantity
)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetProductsForPaymentLink :many
SELECT 
  p.*, 
  plp.merchant_quantity,
  plp.allow_customer_quantity, 
  plp.min_quantity,
  plp.max_quantity
FROM payment_link_products plp
JOIN products p ON p.id = plp.product_id
WHERE plp.payment_link_id = $1;

-- name: DeleteProductFromPaymentLink :exec
UPDATE payment_link_products
SET 
    deleted_at = now(),
    updated_at = now()
WHERE payment_link_id = $1 AND product_id = $2 AND deleted_at IS NULL;

-- name: UpdatePaymentLinkProducts :one
UPDATE payment_link_products 
SET 
    product_id=COALESCE(sqlc.narg('product_id'),product_id),
    merchant_quantity = COALESCE(sqlc.narg('merchant_quantity'), merchant_quantity),
    min_quantity = COALESCE(sqlc.narg('min_quantity'), min_quantity),
    max_quantity = COALESCE(sqlc.narg('max_quantity'), max_quantity),
    allow_customer_quantity = COALESCE(sqlc.narg('allow_customer_quantity'), allow_customer_quantity),
    updated_at = now()
WHERE id = sqlc.arg('id') 
     And payment_link_id=sqlc.arg('payment_link_id') AND deleted_at IS NULL
RETURNING *;
