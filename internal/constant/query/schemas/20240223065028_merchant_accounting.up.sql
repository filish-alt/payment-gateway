CREATE TABLE accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id uuid NOT NULL,
    asset_account_id VARCHAR(255) NOT NULL,
    liability_account_id VARCHAR(255) NOT NULL,
    equity_account_id VARCHAR(255) NOT NULL,
    Revenue_account_id VARCHAR(255) NOT NULL,
    expense_account_id VARCHAR(255) NOT NULL,
    -- Asset Accounts
    bank_accounts VARCHAR(255) NOT NULL,
    bank_in VARCHAR(255) NOT NULL,
    bank_out VARCHAR(255) NOT NULL,
    telebirr_account_in VARCHAR(255) ,
    telebirr_account_out VARCHAR(255),
    enat_bank_account_in VARCHAR(255 ) ,
    enat_bank_account_out VARCHAR(255),
    cbe_account_cbe_birr_cash_in VARCHAR(255),
    cbe_account_cbe_mobile_cash_in VARCHAR(255),
    mpesa_account_in VARCHAR(255) ,
    amhara_bank_account_in VARCHAR(255),
    zemen_bank_account_in VARCHAR(255),
    etswitch_account_in VARCHAR(255),
    receivable_account VARCHAR(255) NOT NULL,
    -- liabilit account
    vat_account VARCHAR(255)  NOT NULL,
    pg_payable VARCHAR(255)  NOT NULL,
    -- equity account
    retained_earnings_account VARCHAR(255) NOT NULL,
    -- revenue account
    merchant_revenue VARCHAR(255) NOT NULL,
    -- expense account
    reimbursement_account VARCHAR(255) NOT NULL,
    gift_account VARCHAR(255) NOT NULL,
    operational_cost_account VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ NULL
);
