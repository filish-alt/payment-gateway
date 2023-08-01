-- Create 'seeds' table
CREATE TABLE IF NOT EXISTS "seeds" (
     name STRING NULL,
     rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
     CONSTRAINT "primary" PRIMARY KEY (rowid ASC),
     FAMILY "primary" (name, rowid)
 );