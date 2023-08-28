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
    pr.created_at,
    pr.updated_at,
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
       'id', b.id,
       'merchant_id', b.merchant_id,
        'name', b.name,
        'phone',b.phone,
        'address',b.address,
        'status',b.status,
        'email',b.email,
        'website',b.website,
        'is_default',b.is_default,
        'created_at',b.created_at
    ) AS branch,
     json_build_object(
       'id', c.id,
       'name', c.name,
       'code', c.code,
       'created_at',c.created_at,
       'status',c.status
    ) AS currency,
     json_build_object(
       'id', m.id,
       'name', m.name,
       'email', m.email,
       'address', m.address,
       'merchant_name', m.merchant_name,
       'phone_number',m.phone_number,
       'license_document',m.license_document,
       'license_number',m.license_number,
       'tin_number',m.tin_number,
       'secret',m.secret,
       'logo',m.logo,
       'recurring',m.recurring,
       'detail',m.detail,
       'return_url',m.return_url,
       'callback_url',m.callback_url,
       'status',m.status,
       'created_at',m.created_at,
       'updated_at',m.updated_at
    ) AS merchant
FROM prices pr
JOIN products p ON pr.product_id = p.id
JOIN branches b ON p.branch_id = b.id
JOIN currencies c ON pr.currency_id = c.id
JOIN merchants m ON (p.merchant_id IS NOT NULL AND p.merchant_id = m.id) OR (b.merchant_id IS NOT NULL AND b.merchant_id = m.id)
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
    frequency_interval
    )  VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) 
RETURNING id,name,product_id,currency_id,description,amount,expiration,frequency,status,recurring_cycle,grace_period::string,created_at;
