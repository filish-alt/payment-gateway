
Update call_backs set locked_cb = CASE WHEN locked = 'YES' THEN true ELSE false END where true;

ALTER TABLE call_backs
Add COLUMN locked boolean not null;