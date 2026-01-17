-- Remove serve_value column from rules table
ALTER TABLE rules DROP COLUMN IF EXISTS serve_value;
