-- name: CreateMerchant :one
INSERT INTO "merchants" (
        "name",
        "email",
        "phone_number",
        "address",
        "merchant_name",
        "license_document",
        "license_number",
        "tin_number",
        "merchant_code",
        "secret",
        "logo",
        "recurring",
        "detail",
        "return_url",
        "callback_url",
        "payment_method_list"
    )
VALUES (
        $1,
        $2,
        $3,
        $4,
        $5,
        $6,
        $7,
        $8,
        $9,
        $10,
        $11,
        $12,
        $13,
        $14,
        $15,
        $16
    )
   ON CONFLICT (tin_number) WHERE deleted_at IS NULL DO UPDATE SET
    updated_at = now()
RETURNING "id",
    "name",
    "status",
    "email",
    "phone_number",
    "address",
    "merchant_name",
    "merchant_code",
    "license_document",
    "license_number",
    "tin_number",
    "secret",
    "logo",
    "recurring",
    "detail",
    "return_url",
    "callback_url",
    "created_at",
    "updated_at",
    "service_fee",
    "payment_method_list";
-- name: CheckMerchantByTINOrLicenseExists :one
SELECT EXISTS (
  SELECT 1
  FROM merchants
  WHERE deleted_at IS NULL
    AND (license_number = $1 OR tin_number = $2)
);
-- name: GetMerchantByID :one
select "id",
    "name",
    "status",
    "email",
    "phone_number",
    "address",
    "merchant_name",
    "merchant_code",
    "license_document",
    "license_number",
    "tin_number",
    "secret",
    "logo",
    "recurring",
    "detail",
    "return_url",
    "callback_url",
    "created_at",
    "updated_at",
    "service_fee",
    "payment_method_list",
    (select json_agg
        (json_build_object
            (
                'id', mbc.id, 
                'status', mbc.status, 
                'merchant_id', mbc.merchant_id,
                'created_at', mbc.created_at, 
                'updated_at', mbc.updated_at,
                'account_number', mbc.account_number,
                'bank_id', mbc.bank_id,
                'default_account', mbc.default_account
            )
        )
    from merchant_bank_accounts mbc where mbc.merchant_id = m.id and mbc.deleted_at is null
    ) as bank_accounts,
    (select json_agg
        (json_build_object
            (
                'id', w.id,
                'merchant_id', w.merchant_id,
                'type', w.type, 
                'wallet_id', w.wallet_id, 
                'name', w.name,
                'description', w.description,
                'created_at', w.created_at,
                'updated_at', w.updated_at
            )
        )
    from wallets w where w.merchant_id = m.id and w.deleted_at is null
    ) as wallets
from merchants m
where m.id = $1
    and m.deleted_at is null;

-- name: GetMerchantByTinNumber :one
select "id",
    "name",
    "status",
    "email",
    "phone_number",
    "address",
    "merchant_name",
    "merchant_code",
    "license_document",
    "license_number",
    "tin_number",
    "secret",
    "logo",
    "recurring",
    "detail",
    "return_url",
    "callback_url",
    "created_at",
    "updated_at",
    "service_fee",
    "payment_method_list"
from merchants m
where m.tin_number = $1
    and deleted_at is null and 
    exists (select id from merchants m where m.id=$2 and m.deleted_at is null and m.status='ACTIVE');
-- name: UpdateMerchant :one
update merchants
set "name" = COALESCE(sqlc.narg('name'), name),
    "status" = COALESCE(sqlc.narg('status'), status),
    "email" = COALESCE(sqlc.narg('email'), email),
    "phone_number" = COALESCE(sqlc.narg('phone_number'), phone_number),
    "address" = COALESCE(sqlc.narg('address'), address),
    "merchant_name" = COALESCE(sqlc.narg('merchant_name'), merchant_name),
    "license_document" = COALESCE(sqlc.narg('license_document'), license_document),
    "license_number" = COALESCE(sqlc.narg('license_number'), license_number),
    "tin_number" = COALESCE(sqlc.narg('tin_number'), tin_number),
    "logo" = COALESCE(sqlc.narg('logo'), logo),
    "recurring" = COALESCE(sqlc.narg('recurring'), recurring),
    "detail" = COALESCE(sqlc.narg('detail'), detail),
    "return_url" = COALESCE(sqlc.narg('return_url'), return_url),
    "callback_url" = COALESCE(sqlc.narg('callback_url'), callback_url),
    "service_fee" = COALESCE(sqlc.narg('service_fee'), service_fee),
    "payment_method_list" = COALESCE(sqlc.narg('payment_method_list'), payment_method_list),
    "updated_at" = now()
where id = $1
    and deleted_at is null
RETURNING "id",
    "name",
    "status",
    "email",
    "phone_number",
    "address",
    "merchant_name",
    "merchant_code",
    "license_document",
    "license_number",
    "tin_number",
    "logo",
    "recurring",
    "detail",
    "return_url",
    "callback_url",
    "created_at",
    "updated_at",
    "service_fee",
   "payment_method_list";
-- name: GetMerchantByPriceID :one
select "m"."id",
    "m"."name",
    "m"."status",
    "m"."email",
    "m"."phone_number",
    "m"."address",
    "m"."merchant_name",
    "m"."merchant_code",
    "m"."license_document",
    "m"."license_number",
    "m"."tin_number",
    "m"."secret",
    "m"."logo",
    "m"."recurring",
    "m"."detail",
    "m"."return_url",
    "m"."callback_url",
    "m"."created_at",
    "m"."updated_at",
    "m"."service_fee",
    "m"."payment_method_list"
from merchants m
    JOIN products p on p.merchant_id = m.id
    JOIN prices pr on pr.product_id = p.id
where pr.id = $1
    and m.deleted_at is null;

-- name: GetMerchantByCode :one
select "id",
    "name",
    "status",
    "email",
    "phone_number",
    "address",
    "merchant_name",
    "license_document",
    "license_number",
    "tin_number",
    "merchant_code",
    "secret",
    "logo",
    "recurring",
    "detail",
    "return_url",
    "callback_url",
    "created_at",
    "updated_at",
    "service_fee",
    "payment_method_list"
from merchants m
where m.merchant_code = $1
  and m.deleted_at is null;

-- name: GetDefaultMerchantBankAccount :one
select 
    mbc.id,
    mbc.merchant_id,
    mbc.account_number,
    mbc.status,
    mbc.default_account,
    mbc.bank_id,
    mbc.created_at,
    mbc.updated_at,
   json_build_object( 
    'id',m.id,
    'name',m.name,
    'status',m.status,
    'email',m.email,
    'phone_number',m.phone_number,
    'address',m.address,
    'merchant_name',m.merchant_name,
    'license_document',m.license_document,
    'license_number',m.license_number,
    'tin_number',m.tin_number,
    'secret',m.secret,
    'logo',m.logo,
    'recurring',m.recurring,
    'detail',m.detail,
    'return_url',m.return_url,
    'callback_url',m.callback_url,
    'created_at',m.created_at,
    'updated_at',m.updated_at,
    'service_fee',m.service_fee,
    'merchant_code',m.merchant_code,
    'payment_method_list',m.payment_method_list) as merchant
from merchant_bank_accounts mbc
JOIN merchants m on m.id=mbc.merchant_id
where 
    m.id = $1 and
    mbc.default_account='YES' and
    mbc.status='ACTIVE' and
    m.status='ACTIVE' and
    mbc.deleted_at is null and 
    m.deleted_at is null;

-- name: CreateMerchantBankAccount :one
INSERT INTO merchant_bank_accounts(account_number,merchant_id,bank_id)
VALUES ($1,$2,$3) 
RETURNING 
id,
merchant_id,
account_number,
status,
default_account,
bank_id,
created_at,
updated_at;

-- name: CreateMerchantAccount :one
insert into "merchant_bank_accounts" (
  "merchant_id" ,
  "account_number" ,
  "bank_id"
)VALUES(
    $1,$2,$3
)
returning id,merchant_id,bank_id,account_number,created_at,updated_at,status,default_account;

-- name: CheckMerchantBankAccount :one
select 
id,
merchant_id,
account_number,
status,
default_account,
bank_id,
created_at,
updated_at from merchant_bank_accounts where bank_id=$1 and account_number =$2 and deleted_at is null;
  
-- name: UpdateMerchantBankAccount :one
update merchant_bank_accounts set 
status=COALESCE(sqlc.narg('status'),status),
default_account=
case 
    when id !=$1 and sqlc.narg('default_account')='YES'::status_bool then 'NO'::status_bool
    when id=$1 then COALESCE(sqlc.narg('default_account'),default_account)
end
where merchant_id=$2 and deleted_at is null
returning id,merchant_id,bank_id,account_number,created_at,updated_at,status,default_account;