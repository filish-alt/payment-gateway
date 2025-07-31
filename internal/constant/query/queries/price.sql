-- name: GetPriceByID :one
SELECT
    pr.id,
    pr.name,
    pr.product_id,
    pr.currency_id,
    pr.description,
    pr.extra,
    pr.amount,
    pr.expiration,
    pr.frequency,
    pr.frequency_interval,
    pr.status,
    pr.recurring_cycle,
    pr.grace_period::string,
    pr.immediate_cancel_require,
    pr.created_at,
    pr.surcharge_merchant,
    pr.service_id,
    json_build_object(
         'id', p.id,
        'name', p.name,
        'branch_id', p.branch_id,
        'merchant_id', p.merchant_id,
        'description', p.description,
        'status', p.status,
        'upgrade_policy', p.upgrade_policy,
        'picture_url', p.picture_url,
        'created_at', p.created_at
    ) AS product,
     json_build_object(
       'id', c.id,
       'name', c.name,
       'code', c.code,
       'created_at',c.created_at,
       'status',c.status
    ) AS currency
FROM prices pr
JOIN products p ON pr.product_id = p.id
JOIN currencies c ON pr.currency_id = c.id
WHERE ((pr.id = $1 and p.merchant_id=$2) or pr.service_id=$3) and pr.deleted_at is null;

-- name: CreatePriceConfig :one
INSERT INTO prices (
    name,
    product_id,
    currency_id,
    description,
    amount,
    expiration,
    frequency,
    extra,
    recurring_cycle,
    grace_period,
    immediate_cancel_require,
    frequency_interval,
    service_id,
    surcharge_merchant
    )  VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
RETURNING id,name,product_id,currency_id,description,amount,expiration,frequency,status,recurring_cycle,grace_period::string,created_at,immediate_cancel_require,frequency_interval,extra,surcharge_merchant,service_id;

-- name: DeletePriceConfig :exec
UPDATE prices set deleted_at = now() 
where deleted_at IS NULL AND id = $1;

-- name: CheckIfAllPricesAreValid :one
SELECT COUNT(*) AS count
FROM prices AS pr
JOIN products AS p ON pr.product_id = p.id
WHERE p.merchant_id = $1
AND pr.id IN (SELECT unnest($2::uuid[]))
And pr.currency_id=$3
GROUP BY p.merchant_id;

-- name: UpdatePriceConfig :one
UPDATE prices SET
"name" = COALESCE(sqlc.narg('name'), prices.name),
"currency_id" = COALESCE(sqlc.narg('currency_id'), prices.currency_id),
"description" = COALESCE(sqlc.narg('description'), prices.description),
"amount" = COALESCE(sqlc.narg('amount'), prices.amount),
"expiration" = COALESCE(sqlc.narg('expiration'), prices.expiration),
"frequency" = COALESCE(sqlc.narg('frequency'), prices.frequency),
"extra" = COALESCE(sqlc.narg('extra'), prices.extra),
"surcharge_merchant" = COALESCE(sqlc.narg('surcharge_merchant'), prices.surcharge_merchant),
"recurring_cycle" = COALESCE(sqlc.narg('recurring_cycle'), prices.recurring_cycle),
"immediate_cancel_require" = COALESCE(sqlc.narg('immediate_cancel_require'), prices.immediate_cancel_require),
"frequency_interval" = COALESCE(sqlc.narg('frequency_interval'), prices.frequency_interval),
"service_id" = COALESCE(sqlc.narg('service_id'), prices.service_id),
grace_period =case
when @grace_period::string!='' then @grace_period::interval else grace_period end,
"status" = COALESCE(sqlc.narg('status'), prices.status),
"updated_at"=now()
From products, merchants
WHERE prices.id = $1 AND prices.deleted_at IS NULL
And products.id = prices.product_id AND products.deleted_at IS NULL
And merchants.id = products.merchant_id AND merchants.deleted_at IS NULL
RETURNING
    prices.id,
    prices.name,
    prices.product_id,
    prices.currency_id,
    prices.description,
    prices.amount,
    prices.expiration,
    prices.frequency,
    prices.surcharge_merchant,
    prices.extra,
    prices.recurring_cycle,
    prices.immediate_cancel_require,
    prices.created_at,
	prices.updated_at,
	prices.frequency_interval,
    prices.grace_period::string,
    prices.service_id,
    prices.status;