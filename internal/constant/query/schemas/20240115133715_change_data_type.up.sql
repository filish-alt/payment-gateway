ALTER TABLE call_backs
ADD COLUMN locked_cb status_bool NOT NULL DEFAULT 'YES';
