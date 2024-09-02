-- Step 1: Alter the column to make it NOT NULL
ALTER TABLE "merchants"
ALTER COLUMN "tin_number" SET NOT NULL;

-- Step 2: Add a unique constraint to the column
ALTER TABLE "merchants"
ADD CONSTRAINT "unique_TIN_number" UNIQUE ("tin_number");