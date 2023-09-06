ALTER TABLE user_subscriptions
ADD COLUMN call_back_url varchar not null,
ADD COLUMN return_url varchar not null,
ADD COLUMN extra JSON;