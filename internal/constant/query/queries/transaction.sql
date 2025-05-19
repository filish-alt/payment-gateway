-- name: CreateTransaction :one
INSERT INTO "transactions" (
  "provider_trans_id",
  "amount",
  "payment_id",
  "customer_id",
  "payment_method",
  "trans_time",
  "status"
) VALUES (
  $1,$2,$3,$4,$5,$6,$7
)RETURNING 
    "id",
    "provider_trans_id",
    "amount",
    "payment_id",
    "customer_id",
    "payment_method",
    "trans_time",
    "status",
    "created_at",
    "updated_at";

-- name: GetTransactionByID :one
SELECT 
t.id,
t.provider_trans_id,
t.amount,
t.trans_time,
t.status,
t.created_at,
t.updated_at,
t.acc_transaction_id,
 json_build_object(
        'id',cu.id,
        'full_name', cu.full_name,
        'merchant_id', cu.merchant_id,
        'phone_number', cu.phone_number,
        'email', cu.email,
        'status', cu.status,
        'created_at', cu.created_at,
        'updated_at', cu.updated_at
    ) AS customer,
     json_build_object(
        'id',pm.id,
        'label', pm.label,
        'name', pm.name,
        'logo', pm.logo,
        'status', pm.status,
        'web_support', pm.web_support,
        'bill_support', pm.bill_support,
        'recurring_support', pm.recurring_support,
        'payout_support', pm.payout_support,
        'created_at', pm.created_at,
        'updated_at', pm.updated_at
    ) AS payment_method,
     json_build_object(
        'id',pi.id,
        'third_party_payment_id', pi.third_party_payment_id,
        'user_subscription_id', pi.user_subscription_id,
        'payment_type', pi.payment_type,
        'amount', pi.amount,
        'currency_id', pi.currency_id,
        'callback_url', pi.callback_url,
        'return_url', pi.return_url,
        'branch_id', pi.branch_id,
        'description', pi.description,
        'extra', pi.extra,
        'customer_phone', pi.customer_phone,
        'status', pi.status,
        'split_bill', pi.split_bill,
        'bill_ref_no', pi.bill_ref_no,
        'created_at', pi.created_at,
        'updated_at', pi.updated_at,
        'updated_at', pi.updated_at
    ) AS payment
from transactions t
join payment_intents pi on pi.id=t.payment_id
join customers cu on cu.id=t.customer_id
join payment_methods pm on pm.id=t.payment_method
where t.id = $1 AND t.deleted_at is null;

-- name: UpdateTransaction :one
UPDATE "transactions" SET
"provider_trans_id" = COALESCE(sqlc.narg('provider_trans_id'), provider_trans_id),
"amount" = COALESCE(sqlc.narg('amount'), amount),
"payment_id" = COALESCE(sqlc.narg('payment_id'), payment_id),
"customer_id" = COALESCE(sqlc.narg('customer_id'), customer_id),
"payment_method" = COALESCE(sqlc.narg('payment_method'), payment_method),
"status" = COALESCE(sqlc.narg('status'), "status"),
"acc_transaction_id" = COALESCE(sqlc.narg('acc_transaction_id'), "acc_transaction_id"),
"updated_at" =now()
WHERE id = $1 and deleted_at is null
RETURNING  
    "id",
    "provider_trans_id",
    "amount",
    "payment_id",
    "customer_id",
    "payment_method",
    "trans_time",
    "status",
    "created_at",
    "updated_at",
    "acc_transaction_id";

-- name: CheckTransactionExists :one
SELECT EXISTS (
        SELECT 1
        FROM transactions
        WHERE provider_trans_id = $1 AND payment_method = $2 AND deleted_at IS NULL
    ) AS transaction_exists;

-- name: GetTransactionByProviderTransID :one
SELECT 
id,
provider_trans_id,
customer_id,
payment_id,
trans_time,
status,
created_at,
updated_at,
amount  FROM transactions
        WHERE provider_trans_id = $1 AND deleted_at IS NULL;
-- name: GetTransactionsByPaymentID :many
SELECT
t.id,
t.provider_trans_id,
t.amount,
t.payment_id,
t.customer_id,
t.trans_time,
t.status,
t.created_at,
t.updated_at,
t.acc_transaction_id,
 json_build_object(
        'id',pm.id,
        'label', pm.label,
        'name', pm.name,
        'logo', pm.logo,
        'status', pm.status,
        'web_support', pm.web_support,
        'bill_support', pm.bill_support,
        'recurring_support', pm.recurring_support,
        'payout_support', pm.payout_support,
        'created_at', pm.created_at,
        'updated_at', pm.updated_at
    ) AS payment_method
FROM transactions t 
JOIN payment_intents pi ON pi.id = t.payment_id
JOIN payment_methods pm ON pm.id = t.payment_method
WHERE pi.id = $1 AND t.status = 'SUCCEEDED' AND t.deleted_at IS NULL;       
