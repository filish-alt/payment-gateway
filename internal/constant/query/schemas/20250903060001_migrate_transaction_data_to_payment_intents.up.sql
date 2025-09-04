-- Migrate transaction data to payment_intents table
-- This consolidates transaction data into payment_intents

-- First, handle payment intents that have exactly one transaction
UPDATE payment_intents pi
SET 
    provider_trans_id = t.provider_trans_id,
    payment_method_id = t.payment_method,
    trans_time = t.trans_time,
    acc_transaction_id = t.acc_transaction_id,
    -- Update status to transaction status if transaction is more recent or payment is still pending
    status = CASE 
        WHEN pi.status = 'PENDING' OR t.updated_at > pi.updated_at THEN t.status 
        ELSE pi.status 
    END,
    updated_at = CASE 
        WHEN t.updated_at > pi.updated_at THEN t.updated_at 
        ELSE pi.updated_at 
    END
FROM transactions t 
WHERE pi.id = t.payment_id 
    AND pi.deleted_at IS NULL 
    AND t.deleted_at IS NULL
    -- Only update payment intents that have exactly one transaction
    AND (
        SELECT COUNT(*) 
        FROM transactions t2 
        WHERE t2.payment_id = pi.id AND t2.deleted_at IS NULL
    ) = 1;

-- For payment intents with multiple transactions, keep the most recent successful one
-- If no successful transaction exists, keep the most recent one
WITH ranked_transactions AS (
    SELECT 
        t.*,
        ROW_NUMBER() OVER (
            PARTITION BY t.payment_id 
            ORDER BY 
                CASE WHEN t.status = 'SUCCEEDED' THEN 1 
                     WHEN t.status = 'FAILED' THEN 3
                     ELSE 2 END,
                t.updated_at DESC
        ) as rn,
        COUNT(*) OVER (PARTITION BY t.payment_id) as transaction_count
    FROM transactions t
    WHERE t.deleted_at IS NULL
),
selected_transactions AS (
    SELECT * 
    FROM ranked_transactions 
    WHERE rn = 1 AND transaction_count > 1
)
UPDATE payment_intents pi
SET 
    provider_trans_id = st.provider_trans_id,
    payment_method_id = st.payment_method,
    trans_time = st.trans_time,
    acc_transaction_id = st.acc_transaction_id,
    status = CASE 
        WHEN pi.status = 'PENDING' OR st.updated_at > pi.updated_at THEN st.status 
        ELSE pi.status 
    END,
    updated_at = CASE 
        WHEN st.updated_at > pi.updated_at THEN st.updated_at 
        ELSE pi.updated_at 
    END
FROM selected_transactions st
WHERE pi.id = st.payment_id
    AND pi.deleted_at IS NULL;
