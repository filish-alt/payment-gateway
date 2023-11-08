CREATE UNIQUE INDEX "unique_default_merchant_bank_account" on merchant_bank_accounts("merchant_id","default_account") where deleted_at is null and default_account='YES';
