-- name: CreateAccounts :one
INSERT INTO 
accounts (merchant_id,user_id, asset_account_id, liability_account_id, equity_account_id, 
Revenue_account_id, expense_account_id, bank_accounts, bank_in,
bank_out, receivable_account,vat_account, retained_earnings_account, 
merchant_revenue, reimbursement_account,gift_account, operational_cost_account,
pg_payable)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15, $16,$17,$18)
RETURNING *;
-- name: GetAccounts :one
SELECT *
FROM accounts
WHERE (merchant_id = $1 OR user_id = $2)
  AND deleted_at IS NULL;

-- name: UpdateAccounts :one
UPDATE accounts
SET
    telebirr_account_in = COALESCE(sqlc.narg('telebirr_account_in'), telebirr_account_in),
    telebirr_account_out = COALESCE(sqlc.narg('telebirr_account_out'), telebirr_account_out),
    airtime_account_in = COALESCE(sqlc.narg('airtime_account_in'), airtime_account_in),
    airtime_account_out = COALESCE(sqlc.narg('airtime_account_out'), airtime_account_out),
    enat_bank_account_in = COALESCE(sqlc.narg('enat_bank_account_in'), enat_bank_account_in),
    enat_bank_account_out = COALESCE(sqlc.narg('enat_bank_account_out'), enat_bank_account_out),
    cbe_account_cbe_birr_cash_in = COALESCE(sqlc.narg('cbe_account_cbe_birr_cash_in'), cbe_account_cbe_birr_cash_in),
    cbe_account_cbe_mobile_cash_in = COALESCE(sqlc.narg('cbe_account_cbe_mobile_cash_in'), cbe_account_cbe_mobile_cash_in),
    mpesa_account_in = COALESCE(sqlc.narg('mpesa_account_in'), mpesa_account_in),
    amhara_bank_account_in = COALESCE(sqlc.narg('amhara_bank_account_in'), amhara_bank_account_in),
    zemen_bank_account_in = COALESCE(sqlc.narg('zemen_bank_account_in'), zemen_bank_account_in),
    etswitch_account_in = COALESCE(sqlc.narg('etswitch_account_in'), etswitch_account_in),
    user_id = COALESCE(sqlc.narg('user_id'), user_id),
    updated_at = now()
WHERE
    id = $1
    AND deleted_at IS NULL
RETURNING *;


