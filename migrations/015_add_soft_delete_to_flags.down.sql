-- Drop the partial index
DROP INDEX idx_flags_project_key_active;

-- Restore the unconditional unique constraint
-- Note: This might fail if there are duplicates (soft deleted items with same key).
-- In a real revert scenario, we might need to purge deleted items first.
DELETE FROM flags WHERE deleted_at IS NOT NULL;
ALTER TABLE flags ADD CONSTRAINT flags_project_id_key_key UNIQUE (project_id, key);

-- Remove the deleted_at column
ALTER TABLE flags DROP COLUMN deleted_at;
