-- Up migration: Remove variations
DROP TABLE IF EXISTS flag_variations;
ALTER TABLE rules DROP COLUMN IF EXISTS variation_id;
