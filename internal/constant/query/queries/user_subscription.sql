-- name: CreateUserSubscription :one
WITH inserted AS (
  INSERT INTO
    "user_subscriptions" ("customer_id", "price_id","third_party_id","call_back_url","return_url","extra","payment_method_list")
  VALUES
    ($1, $2,$3,$4,$5,$6,$7) ON CONFLICT ("customer_id", "price_id") where status='PENDING' or (status IN ('ACTIVE','PASSDUE') and cancel_at_period_end = 'NO')
  DO
  UPDATE SET "updated_at" = now() RETURNING *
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
  prices.frequency_interval AS price_frequency_interval,
  prices.recurring_cycle AS price_recurring_cycle,
  prices.product_id AS price_product_id,
  prices.description AS price_description,
  prices.grace_period::string As price_grace_period,
  prices.created_at AS price_created_at,
  prices.updated_at AS price_updated_at,
  prices.extra as price_extra,
  prices.immediate_cancel_require as price_immediate_cancel_require,
  prices.surcharge_merchant as price_surcharge_merchant,
  prices.service_id as price_service_id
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
"cancel_at_period_end" = COALESCE(sqlc.narg('cancel_at_period_end'), cancel_at_period_end),
"cancellation_detail" = COALESCE(sqlc.narg('cancellation_detail'), cancellation_detail),
"discount_id" = COALESCE(sqlc.narg('discount_id'), discount_id),
"payment_method_list" = COALESCE(sqlc.narg('payment_method_list'), payment_method_list),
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
created_at,
return_url,
call_back_url,
cancellation_detail,
payment_method_list,
extra;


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
pr.extra as price_extra,
pr.frequency AS price_frequency,
pr.frequency_interval AS price_frequency_interval,
pr.recurring_cycle AS price_recurring_cycle,
pr.product_id AS price_product_id,
pr.description AS price_description,
pr.grace_period::string As price_grace_period,
pr.created_at AS price_created_at,
pr.immediate_cancel_require AS price_immediate_cancel_require,
pr.surcharge_merchant AS price_surcharge_merchant,
pr.service_id as price_service_id,
pr.updated_at AS price_updated_at
from user_subscriptions us
JOIN customers cu ON us.customer_id = cu.id
JOIN prices pr ON us.price_id = pr.id
WHERE (us."id" = $2 OR (us."third_party_id" = $1 AND $1 != '')) and pr.deleted_at is null and cu.deleted_at is null and us.deleted_at is null;

-- name: GetUserSubscriptionsByMethodID :one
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
  pr.frequency_interval AS price_frequency_interval,
  pr.recurring_cycle AS price_recurring_cycle,
  pr.grace_period::string As price_grace_period,
  pr.product_id AS price_product_id,
  pr.description AS price_description,
  pr.created_at AS price_created_at,
  pr.updated_at AS price_updated_at,
  pr.extra as price_extra,
  pr.immediate_cancel_require as price_immediate_cancel_require,
  pr.surcharge_merchant as price_surcharge_merchant,
  pr.service_id as price_service_id
FROM user_subscriptions us
JOIN user_subscription_payment_methods uspm ON uspm.user_subscription_id = us.id
JOIN customers cu ON us.customer_id = cu.id
JOIN prices pr ON us.price_id = pr.id WHERE
    uspm.id = $1 and pr.deleted_at is null and cu.deleted_at is null  and us.deleted_at is null AND uspm.deleted_at IS NULL;                                                                                                                                                           


-- name: GetUserSubscriptionsToBeCancelled :many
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
  pr.frequency_interval AS price_frequency_interval,
  pr.recurring_cycle AS price_recurring_cycle,
  pr.grace_period::string As price_grace_period,
  pr.product_id AS price_product_id,
  pr.description AS price_description,
  pr.created_at AS price_created_at,
  pr.updated_at AS price_updated_at,
  pr.extra as price_extra,
  pr.immediate_cancel_require as price_immediate_cancel_require,
  pr.service_id as price_service_id,
  pr.surcharge_merchant as price_surcharge_merchant
FROM user_subscriptions us
JOIN customers cu ON us.customer_id = cu.id
JOIN prices pr ON us.price_id = pr.id WHERE
    us.cancel_at_period_end = 'YES' and us.status='ACTIVE' AND us.next_payment_expected < NOW() and pr.deleted_at is null and cu.deleted_at is null  and us.deleted_at is null; 

-- name: GetActiveUserSubscriptions :many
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
pr.frequency_interval AS price_frequency_interval,
pr.recurring_cycle AS price_recurring_cycle,
pr.product_id AS price_product_id,
pr.description AS price_description,
pr.grace_period::string AS price_grace_period,
pr.created_at AS price_created_at,
pr.extra as price_extra,
pr.immediate_cancel_require AS price_immediate_cancel_require,
pr.surcharge_merchant AS price_surcharge_merchant,
pr.service_id as price_service_id,
pr.updated_at AS price_updated_at
FROM user_subscriptions us
JOIN customers cu ON us.customer_id = cu.id AND cu.deleted_at IS NULL
JOIN prices pr ON us.price_id = pr.id and pr.deleted_at IS NULL
JOIN user_subscription_payment_methods uspm ON uspm.user_subscription_id = us.id AND uspm.status = 'ACTIVE'
WHERE us.deleted_at IS NULL
  AND us.status in ( 'ACTIVE' ,'PASSDUE') AND us.cancel_at_period_end='NO'
  AND us.next_payment_expected < NOW()
  AND (uspm.failed_attempts IS NULL OR uspm.failed_attempts < @max_retry_attempts::int)
  AND NOT EXISTS (
    SELECT 1
    FROM payment_intents pi_processing
    WHERE pi_processing.user_subscription_method_id = uspm.id
      AND pi_processing.status = 'PROCESSING'
  );

-- name: GetUserSubscriptionDetail :one
SELECT 
  us.id,
   us.status,
   us.created_at,
   us.remark,
   us.third_party_id,
   us.call_back_url,
   us.return_url,
   us.extra,
   us.cancellation_detail,
   us.payment_method_list,
   cu.id AS customer_id,
   cu.full_name AS customer_full_name,
   cu.merchant_id AS merchant_id,
   cu.phone_number AS customer_phone,
   cu.email AS customer_email,
   cu.status AS customer_status,
   cu.created_at AS customer_created_at,
   cu.updated_at AS customer_updated_at,
    (
        SELECT JSON_AGG(
            json_build_object(
              'id',  uspm.id,
              'user_subscription_id',  uspm.user_subscription_id,
              'payment_method_id',  uspm.payment_method_id,
              'total_cycles_paid', uspm.total_cycles_paid,
              'status',  uspm.status,
              'created_at',  uspm.created_at,
              'updated_at',  uspm.updated_at
            )
        )
        FROM user_subscription_payment_methods uspm
        WHERE us.ID = uspm.user_subscription_id
    ) AS uspm,
 json_build_object(
 'id', pr.id,
    'name',pr.name,
    'product_id',pr.product_id,
    'currency_id',pr.currency_id,
    'description',pr.description,
    'amount',pr.amount,
    'expiration',pr.expiration,
    'frequency',pr.frequency,
    'frequency_interval',pr.frequency_interval,
    'status',pr.status,
    'recurring_cycle',pr.recurring_cycle,
    'grace_period',pr.grace_period::string,
    'immediate_cancel_require',pr.immediate_cancel_require,
    'created_at',pr.created_at,
    'surcharge_merchant',pr.surcharge_merchant,
    'service_id',pr.service_id,
    'extra',pr.extra
    ) as price,
  json_build_object(
        'id', p.id,
        'name', p.name,
        'branch_id', p.branch_id,
        'merchant_id', p.merchant_id,
        'description', p.description,
        'status', p.status,
        'upgrade_policy', p.upgrade_policy,
        'created_at', p.created_at
    ) AS product,
     json_build_object(
       'id', c.id,
       'name', c.name,
       'code', c.code,
       'created_at',c.created_at,
       'status',c.status
    ) AS currency,
    json_build_object(
      'id',m.id,
      'name',m.name,
      'status',m.status,
      'email',m.email,
      'phone_number',m.phone_number,
      'address',m.address,
      'merchant_name',m.merchant_name,
      'logo',m.logo,
      'payment_method_list',m.payment_method_list,
      'created_at',m.created_at
    ) as merchant
FROM user_subscriptions us
JOIN prices pr ON us.price_id = pr.id 
JOIN products p ON pr.product_id = p.id
JOIN currencies c ON pr.currency_id = c.id
JOIN merchants m ON m.id = p.merchant_id
JOIN customers cu ON us.customer_id = cu.id
WHERE
 us.id = $1 and pr.deleted_at is null and c.deleted_at is null 
 and us.deleted_at is null AND c.deleted_at IS NULL AND cu.deleted_at IS NULL;                                                                                                                                                           


-- name: GetActiveUserSubscriptionByCustomerIDandProductID :one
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
pr.frequency_interval AS price_frequency_interval,
pr.recurring_cycle AS price_recurring_cycle,
pr.product_id AS price_product_id,
pr.description AS price_description,
pr.grace_period::string As price_grace_period,
pr.created_at AS price_created_at,
pr.immediate_cancel_require AS price_immediate_cancel_require,
pr.surcharge_merchant AS price_surcharge_merchant,
pr.service_id AS price_service_id,
pr.updated_at AS price_updated_at,
pr.extra as price_extra
from user_subscriptions us
JOIN customers cu ON us.customer_id = cu.id
JOIN prices pr ON us.price_id = pr.id
WHERE us.customer_id = $1 AND pr.product_id = $2 
and pr.id!=$3 
and (us.status in ('PASSDUE','ACTIVE') and us.cancel_at_period_end = 'NO') 
and pr.deleted_at is null and cu.deleted_at is null 
and us.deleted_at is null;

-- name: CheckIfCustomerHaveInProcessSubscriptions :one
SELECT EXISTS (
    SELECT 1 
    FROM user_subscriptions us 
    WHERE customer_id = $1 
        AND status = 'PROCESSING' 
        AND deleted_at IS NULL
);
-- name: CancelSubscriptionsOnPlanDeletion :exec
UPDATE user_subscriptions AS us
SET status = 'CANCELLING'
WHERE price_id = $1
  AND status IN ('ACTIVE', 'PASSDUE')
  AND deleted_at IS NULL;

-- name: CancelUserSubscriptionOnProductDeletion :exec
WITH prices_to_cancel AS (
  UPDATE prices
  SET deleted_at = NOW()
  WHERE product_id = $1
    AND deleted_at IS NULL
  RETURNING id
)
UPDATE user_subscriptions AS us
SET status = 'CANCELLING'
WHERE price_id IN (SELECT id FROM prices_to_cancel)
  AND status IN ('ACTIVE', 'PASSDUE');


-- name: GetUserSubscriptionsWithStatusCancelling :many
SELECT
    us.*,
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
    pr.frequency_interval AS price_frequency_interval,
    pr.recurring_cycle AS price_recurring_cycle,
    pr.product_id AS price_product_id,
    pr.description AS price_description,
    pr.grace_period::string AS price_grace_period,
    pr.created_at AS price_created_at,
    pr.extra as price_extra,
    pr.immediate_cancel_require AS price_immediate_cancel_require,
    pr.surcharge_merchant AS price_surcharge_merchant,
    pr.service_id AS price_service_id,
    pr.updated_at AS price_updated_at
FROM
    user_subscriptions us
JOIN
    customers cu ON us.customer_id = cu.id
JOIN
    prices pr ON us.price_id = pr.id
JOIN
    user_subscription_payment_methods uspm ON uspm.user_subscription_id = us.id
WHERE
    pr.deleted_at IS NULL
    AND cu.deleted_at IS NULL
    AND us.deleted_at IS NULL
    AND us.status = 'CANCELLING'
    AND uspm.status = 'ACTIVE'
ORDER BY
    us.next_payment_expected,
    pr.frequency;


-- name: CheckDiscountUsage :one
WITH usage_stats AS (
  SELECT
    COUNT(*) FILTER(WHERE customer_id = @customer_id::uuid) AS customer_count,
    COUNT(*) AS total_count
  FROM user_subscriptions
  WHERE discount_id = @discount_id::uuid 
    AND status NOT IN ('FAILED', 'EXPIRED')  
),
current_price_and_discount AS (
  SELECT 
    pr.amount AS price, 
    pd.amount AS discount
  FROM prices pr
  JOIN plan_discounts pd ON pr.id = pd.price_id 
  WHERE pr.id = @price_id::uuid 
    AND pd.discount_id = @discount_id::uuid
),
total_flat_discount AS (
  SELECT 
    SUM(pd.amount) AS total_amount
  FROM user_subscriptions us
  JOIN plan_discounts pd 
    ON us.discount_id = pd.discount_id 
    AND us.price_id = pd.price_id
  WHERE us.discount_id = @discount_id::uuid 
    AND us.status NOT IN ('FAILED', 'EXPIRED')
  GROUP BY pd.discount_id
),
total_percent_discount AS (
  SELECT 
    SUM(pr.amount*pd.amount/100) AS total_amount
  FROM user_subscriptions us
  JOIN prices pr 
    ON us.price_id = pr.id
  JOIN plan_discounts pd 
    ON us.discount_id = pd.discount_id 
    AND us.price_id = pd.price_id
  WHERE us.discount_id = @discount_id::uuid 
    AND us.status NOT IN ('FAILED', 'EXPIRED')
  GROUP BY pd.discount_id  
)

SELECT 1
FROM discounts d
WHERE d.id = @discount_id::uuid 
    -- Check if the user hasn't exceeded their personal redemption limit
    AND d.max_redemption_per_user > COALESCE(
      (SELECT customer_count FROM usage_stats), 0
      )
    AND (
        -- Case 1: FLAT discount with max budget not exceeded
        (
          d.discount_type = 'FLAT' 
          AND d.max_budget IS NOT NULL 
          AND d.max_budget >= (
            COALESCE((SELECT total_amount FROM total_flat_discount), 0) 
            + (SELECT discount FROM current_price_and_discount)
          )
        )
        -- Case 2: Either discount type with global redemption limit not reached
        OR (
          (d.discount_type = 'FLAT' OR d.discount_type = 'PERCENT') 
          AND d.max_redemption IS NOT NULL 
          AND d.max_redemption > COALESCE((SELECT total_count FROM usage_stats), 0)
        )
        -- Case 3: PERCENT discount with max budget not exceeded
        OR (
          d.discount_type = 'PERCENT' 
          AND d.max_budget IS NOT NULL 
          AND d.max_budget >= (
            COALESCE((SELECT total_amount FROM total_percent_discount), 0) 
            + (
              (SELECT price FROM current_price_and_discount)
              *(SELECT discount FROM current_price_and_discount)
              / 100
              )
            )
          )
      );

-- name: ExpireSubscriptions :exec
UPDATE user_subscriptions
SET status = 'EXPIRED'
WHERE status IN ('PROCESSING', 'PENDING')
AND "updated_at" < now() - @waiting_time::INTERVAL;

-- name: GetUserSubscriptionByToCancelled :one
SELECT
    us.*,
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
    pr.frequency_interval AS price_frequency_interval,
    pr.recurring_cycle AS price_recurring_cycle,
    pr.product_id AS price_product_id,
    pr.description AS price_description,
    pr.grace_period::string AS price_grace_period,
    pr.created_at AS price_created_at,
    pr.extra as price_extra,
    pr.immediate_cancel_require AS price_immediate_cancel_require,
    pr.surcharge_merchant AS price_surcharge_merchant,
    pr.service_id AS price_service_id,
    pr.updated_at AS price_updated_at
FROM
    user_subscriptions us
JOIN
    customers cu ON us.customer_id = cu.id
JOIN
    prices pr ON us.price_id = pr.id
WHERE
    pr.deleted_at IS NULL
    AND cu.deleted_at IS NULL
    AND us.deleted_at IS NULL
    AND us.status in ('ACTIVE','PASSDUE','PENDING','EXPIRED')
    AND cu.id = @customer_id
    AND pr.id = @price_id
ORDER BY
    us.next_payment_expected,
    pr.frequency;
-- name: GetUserSubscriptionsWithStatusPending :many
SELECT
    us.*,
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
    pr.frequency_interval AS price_frequency_interval,
    pr.recurring_cycle AS price_recurring_cycle,
    pr.product_id AS price_product_id,
    pr.description AS price_description,
    pr.grace_period::string AS price_grace_period,
    pr.created_at AS price_created_at,
    pr.extra as price_extra,
    pr.immediate_cancel_require AS price_immediate_cancel_require,
    pr.surcharge_merchant AS price_surcharge_merchant,
    pr.service_id AS price_service_id,
    pr.updated_at AS price_updated_at
FROM
    user_subscriptions us
JOIN
    customers cu ON us.customer_id = cu.id
JOIN
    prices pr ON us.price_id = pr.id
WHERE
    pr.deleted_at IS NULL
    AND cu.deleted_at IS NULL
    AND us.deleted_at IS NULL
    AND us.status in ('PENDING','EXPIRED')
    AND pr.service_id is not null;


-- name: CheckIfCustomerHaveActiveSubscription :one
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
    pr.frequency_interval AS price_frequency_interval,
    pr.recurring_cycle AS price_recurring_cycle,
    pr.product_id AS price_product_id,
    pr.description AS price_description,
    pr.grace_period::string AS price_grace_period,
    pr.created_at AS price_created_at,
    pr.extra as price_extra,
    pr.immediate_cancel_require AS price_immediate_cancel_require,
    pr.surcharge_merchant AS price_surcharge_merchant,
    pr.service_id AS price_service_id,
    pr.updated_at AS price_updated_at
from user_subscriptions us
JOIN prices pr ON us.price_id = pr.id
JOIN
    customers cu ON us.customer_id = cu.id
WHERE us.customer_id = $1
and (us.status in ('PASSDUE','ACTIVE') and us.cancel_at_period_end = 'NO') 
and pr.deleted_at is null and cu.deleted_at is null 
and us.deleted_at is null;
