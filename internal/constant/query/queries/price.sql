-- name: GetPriceByID :one
SELECT
    pr.id,
    pr.name,
    pr.product_id,
    pr.currency_id,
    pr.description,
    pr.amount,
    pr.expiration,
    pr.frequency,
    pr.frequency_interval,
    pr.status,
    pr.recurring_cycle,
    pr.grace_period::string,
    pr.immediate_cancell_require,
    pr.created_at,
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
    ) AS currency
FROM prices pr
JOIN products p ON pr.product_id = p.id
JOIN currencies c ON pr.currency_id = c.id
WHERE pr.id = $1 and pr.deleted_at is null;

-- name: CreatePriceConfig :one
INSERT INTO prices (
    name,
    product_id,
    currency_id,
    description,
    amount,
    expiration,
    frequency,
    recurring_cycle,
    grace_period,
    immediate_cancell_require,
    frequency_interval
    )  VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) 
RETURNING id,name,product_id,currency_id,description,amount,expiration,frequency,status,recurring_cycle,grace_period::string,created_at,immediate_cancell_require;

-- name: GetPricesByMerchantID :many
SELECT
    pr.id,
    pr.name,
    pr.product_id,
    pr.currency_id,
    pr.description,
    pr.amount,
    pr.expiration,
    pr.frequency,
    pr.frequency_interval,
    pr.status,
    pr.recurring_cycle,
    pr.grace_period::string,
    pr.immediate_cancell_require,
    pr.created_at,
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
    ) AS currency
FROM prices pr
JOIN products p ON pr.product_id = p.id
JOIN currencies c ON pr.currency_id = c.id
WHERE p.merchant_id = $1 and pr.deleted_at is null;