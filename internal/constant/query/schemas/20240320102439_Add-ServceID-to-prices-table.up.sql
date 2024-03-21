Alter table prices add column service_id varchar(255) default NULL;
-- Create a unique constraint that applies only when the field is not empty
CREATE UNIQUE INDEX unique_constraint_name ON prices (service_id) WHERE service_id IS NOT NULL;

-- Add a check constraint to allow empty values
ALTER TABLE prices ADD CONSTRAINT allow_empty_check CHECK (service_id IS NULL OR service_id = '');