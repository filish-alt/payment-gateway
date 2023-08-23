-- name: CreateUserSubscription :one
WITH inserted AS (
  INSERT INTO
    "user_subscriptions" ("customer_id", "price_id","third_party_id")
  VALUES
    ($1, $2,$3) ON CONFLICT ("customer_id", "price_id") 
  DO
  UPDATE SET "customer_id" = excluded."customer_id" RETURNING *
)
SELECT
  inserted.*,
  customers.id AS customer_id,
  customers.full_name AS customer_full_name,
  customers.merchant_id AS merchant_id,
  customers.phone_number AS customer_phone,
  customers.email AS customer_email,
  customers.status AS customer_status,
  customers.created_at AS customer_created_at,
  customers.updated_at AS customer_updated_at,
  prices.id AS price_id,
  prices.name AS price_name,
  prices.currency_id AS price_currency_id,
  prices.amount AS price_amount,
  prices.expiration AS price_expiration,
  prices.status AS price_status,
  prices.frequency AS price_frequency,
  prices.recurring_cycle AS price_recurring_cycle,
  prices.product_id AS price_product_id,
  prices.description AS price_description,
  prices.created_at AS price_created_at,
  prices.updated_at AS price_updated_at
FROM
  inserted
  JOIN customers ON inserted.customer_id = customers.id
  JOIN prices ON inserted.price_id = prices.id;


-- name: UpdateUserSubscription :one
UPDATE "user_subscriptions" as us
SET
"last_paid" = COALESCE(sqlc.narg('last_paid'), last_paid),
"status" = COALESCE(sqlc.narg('status'), status),
"next_payment_expected" = COALESCE(sqlc.narg('next_payment_expected'), next_payment_expected),
"total_cycles_paid" = COALESCE(sqlc.narg('total_cycles_paid'), total_cycles_paid),
"remark" = COALESCE(sqlc.narg('remark'), remark),
"trial_start" = COALESCE(sqlc.narg('trial_start'), trial_start),
"cancelled_at" = COALESCE(sqlc.narg('cancelled_at'), cancelled_at),
"trial_end" = COALESCE(sqlc.narg('trial_end'), trial_end),
"current_period_start" = COALESCE(sqlc.narg('current_period_start'), current_period_start),
"current_period_end" = COALESCE(sqlc.narg('current_period_end'), current_period_end),
"require_payment_initiation" = COALESCE(sqlc.narg('require_payment_initiation'), require_payment_initiation),
"updated_at"=now()
WHERE id = $1
RETURNING 
id, 
last_paid,
status,
next_payment_expected,
third_party_id,
total_cycles_paid,
remark,
trial_start,
trial_end,
current_period_start,
current_period_end,
cancelled_at,
updated_at,
created_at;


-- name: GetUserSubscriptionByID :one
SELECT us.*,
cu.id AS customer_id,
cu.full_name AS customer_full_name,
cu.merchant_id AS merchant_id,
cu.phone_number AS customer_phone,
cu.email AS customer_email,
cu.status AS customer_status,
cu.created_at AS customer_created_at,
cu.updated_at AS customer_updated_at,
pr.id AS price_id,
pr.name AS price_name,
pr.currency_id AS price_currency_id,
pr.amount AS price_amount,
pr.expiration AS price_expiration,
pr.status AS price_status,
pr.frequency AS price_frequency,
pr.recurring_cycle AS price_recurring_cycle,
pr.product_id AS price_product_id,
pr.description AS price_description,
pr.created_at AS price_created_at,
pr.updated_at AS price_updated_at
from user_subscriptions us
JOIN customers cu ON us.customer_id = cu.id
JOIN prices pr ON us.price_id = pr.id
WHERE us.id =$1 and pr.deleted_at is null and cu.deleted_at is null and us.deleted_at is null;

-- name: GetUserSubscriptionsByMethodID :one
SELECT
    uspm.id,
    uspm.user_subscription_id,
    uspm.payment_method_id,
    uspm.status,
    json_build_object(
        'id',us.id,
        'price_id', us.price_id,
        'status', us.status,
        'last_paid', us.last_paid,
        'next_payment_expected', us.next_payment_expected,
        'total_cycles_paid', us.total_cycles_paid,
        'remark', us.remark,
        'processor_initiated', us.processor_initiated,
        'trial_start', us.trial_start,
        'trial_end', us.trial_end,
        'current_period_start', us.current_period_start,
        'current_period_end', us.current_period_end,
        'cancelled_at', us.cancelled_at,
        'require_payment_initiation', us.require_payment_initiation,
        'third_party_id', us.third_party_id,
        'created_at', us.created_at,
        'updated_at', us.updated_at
    ) AS user_subscription,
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
        'id',pr.id,
        'name', pr.name,
        'product_id', pr.product_id,
        'currency_id', pr.currency_id,
        'amount', pr.amount,
        'expiration', pr.expiration,
        'description', pr.description,
        'frequency', pr.frequency,
        'frequency_interval', pr.frequency_interval,
        'status', pr.status,
        'recurring_cycle', pr.recurring_cycle,
        'created_at', pr.created_at,
        'updated_at', pr.updated_at
    ) AS price
FROM
    user_subscription_payment_methods uspm
JOIN user_subscriptions us ON us.id = uspm.user_subscription_id
JOIN prices pr ON us.price_id = pr.id
JOIN customers cu ON us.customer_id = cu.id
JOIN payment_methods pm ON uspm.payment_method_id = pm.id
WHERE
    uspm.id = $1 and pm.deleted_at is null  and cu.deleted_at is null and us.deleted_at is null AND uspm.deleted_at IS NULL and pr.deleted_at is null  
LIMIT 1;
