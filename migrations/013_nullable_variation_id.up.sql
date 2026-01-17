-- Make variation_id nullable and drop foreign key constraint for inline serveValue support
ALTER TABLE rules ALTER COLUMN variation_id DROP NOT NULL;
ALTER TABLE rules DROP CONSTRAINT IF EXISTS rules_variation_id_fkey;
