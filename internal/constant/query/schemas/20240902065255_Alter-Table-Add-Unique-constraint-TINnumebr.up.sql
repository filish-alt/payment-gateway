-- Step 1: Alter the column to make it NOT NULL
ALTER TABLE "merchants"
ALTER COLUMN "tin_number" SET NOT NULL;

-- Step 2: Adding a unique constraint on tin_number for non-deleted merchants
CREATE UNIQUE INDEX unique_TIN_number_not_deleted
ON your_table_name (tin_number)
WHERE deleted_at IS NULL;