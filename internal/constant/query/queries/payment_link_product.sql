-- name: AddProductToPaymentLink :exec
INSERT INTO payment_link_products (
 payment_link_id, product_id,merchant_quantity,
  allow_customer_quantity, min_quantity, max_quantity
)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetProductsForPaymentLink :many
SELECT 
  p.*, plp.merchant_quantity, plp.allow_customer_quantity, plp.min_quantity, plp.max_quantity
FROM payment_link_products plp
JOIN products p ON p.id = plp.product_id
WHERE plp.payment_link_id = $1;

-- name: DeleteProductFromPaymentLink :exec
DELETE FROM payment_link_products
WHERE payment_link_id = $1 AND product_id = $2;

