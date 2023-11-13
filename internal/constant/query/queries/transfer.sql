-- name: CreateTransfer :one
INSERT INTO transfers(
    "recipient_account",
    "recipient_name",
    "transfer_amount",
    "payment_reference",
    "bank_identifier",
    "transfer_source",
    "return_url",
    "callback_url",
    "extra",
    "merchant_id"
)
values (
    $1,$2,$3,$4,$5,$6,$7,$8,$9,$10
)
RETURNING id,
created_at,
updated_at,
status,
recipient_account,
recipient_name,
transfer_amount,
payment_reference,
bank_identifier,
transfer_source,
callback_url,
return_url,
extra,
merchant_id;