-- Create 'seeds' table
CREATE TABLE  "seeds" (
     name STRING NULL,
    "rowid" INT8 DEFAULT unique_rowid(),
     CONSTRAINT "primary" PRIMARY KEY (rowid),
     FAMILY "primary" (name, rowid)
 );