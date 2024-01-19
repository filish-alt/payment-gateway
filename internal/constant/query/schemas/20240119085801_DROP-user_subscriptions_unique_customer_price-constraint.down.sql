CREATE UNIQUE INDEX user_subscriptions_unique_customer_price on user_subscriptions(customer_id , price_id )
 WHERE (status = 'PENDING') OR (status='ACTIVE' AND cancel_at_period_end = 'NO');