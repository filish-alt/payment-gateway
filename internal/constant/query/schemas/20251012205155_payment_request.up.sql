
CREATE TYPE payment_request_status_enum AS ENUM (
    'PENDING',     
    'ACCEPTED',    
    'DECLINED',    
    'PAID',        
    'EXPIRED',     
    'CANCELED',    
    'FAILED'       
);


CREATE TABLE payment_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    requester_id STRING NOT NULL,                   
    payer_id STRING NOT NULL,                       
    amount DECIMAL(15,2) NOT NULL CHECK (amount > 0),
    currency_id UUID NOT NULL,
    note TEXT NOT NULL,
    decline_reason TEXT,
    cancel_reason TEXT,

    status payment_request_status_enum NOT NULL DEFAULT 'PENDING',
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,           
    
    CONSTRAINT fk_payment_requests_requester FOREIGN KEY (requester_id) REFERENCES users(sso_id) ON DELETE CASCADE,
    CONSTRAINT fk_payment_requests_payer FOREIGN KEY (payer_id) REFERENCES users(sso_id) ON DELETE CASCADE,
    CONSTRAINT fk_payment_requests_currency FOREIGN KEY (currency_id) REFERENCES currencies(id) ON DELETE RESTRICT,
    

    CONSTRAINT chk_payment_requests_different_users 
        CHECK (requester_id != payer_id),
    
    CONSTRAINT chk_payment_requests_valid_expiry 
        CHECK (expires_at IS NULL OR expires_at > created_at)

);

ALTER TABLE payment_intents ADD COLUMN payment_request_id UUID NULL;
ALTER TABLE payment_intents ADD CONSTRAINT fk_payment_intents_payment_request_id 
    FOREIGN KEY (payment_request_id) REFERENCES payment_requests(id) ON DELETE CASCADE;

