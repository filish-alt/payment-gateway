-- Create or replace the trigger function
CREATE OR REPLACE FUNCTION notify_call_backs_insert()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    PERFORM pg_notify('call_backs_insert', NEW.id::TEXT);
    RETURN NEW;
END;
$$;

-- Create the trigger
CREATE TRIGGER trigger_notify_call_backs_insert
AFTER INSERT
ON call_backs
FOR EACH ROW
EXECUTE FUNCTION notify_call_backs_insert();