-- name: CreateSplitPaymentRule :one
INSERT into
    split_payment_rules(
        payment_intent_id,
        merchant_id,
        split_ratio,
        split_type
    )
values
($1, $2, $3, $4) RETURNING id,
    payment_intent_id,
    split_ratio,
    split_type,
    status,
    merchant_id,
    created_at,
    updated_at;