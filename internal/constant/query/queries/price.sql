-- name: GetPriceByID :one
SELECT
    pr.*,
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
        'create_at',b.created_at
    ) AS branch
FROM prices pr
JOIN products p ON pr.product_id = p.id
JOIN branches b ON p.branch_id = b.id
WHERE pr.id = $1;

-- name: CreatePriceConfig :one
INSERT INTO prices (name,product_id,currency_id,description,amount,expiration,frequency,recurring_cycle)  VALUES ($1,$2,$3,$4,$5,$6,$7,$8) 
RETURNING id,name,product_id,currency_id,description,amount,expiration,frequency,status,recurring_cycle,created_at;
