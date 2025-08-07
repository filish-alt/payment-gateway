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
    product_id=COALESCE($2,product_id),
    merchant_quantity = COALESCE($3, merchant_quantity),
    min_quantity = COALESCE($4, min_quantity),
    max_quantity = COALESCE($5, max_quantity),
    allow_customer_quantity = COALESCE($6, allow_customer_quantity),
    updated_at = now()
WHERE id = $1 And payment_link_id=$7 AND deleted_at IS NULL
RETURNING *;
