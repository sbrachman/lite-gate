-- Add deleted_at column to flags
ALTER TABLE flags ADD COLUMN deleted_at TIMESTAMPTZ DEFAULT NULL;

-- Drop the unconditional unique constraint on (project_id, key)
ALTER TABLE flags DROP CONSTRAINT flags_project_id_key_key;

-- Add a partial unique index that only enforces uniqueness for non-deleted flags
CREATE UNIQUE INDEX idx_flags_project_key_active ON flags(project_id, key) WHERE deleted_at IS NULL;
