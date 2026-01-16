-- Remove metadata column
ALTER TABLE audit_logs DROP COLUMN IF EXISTS metadata;

-- Remove index
DROP INDEX IF EXISTS idx_audit_logs_project;

-- Remove project_id column
ALTER TABLE audit_logs DROP COLUMN IF EXISTS project_id;
