-- Add project_id to audit_logs for scoping
ALTER TABLE audit_logs ADD COLUMN project_id UUID REFERENCES projects(id) ON DELETE CASCADE;

-- Add index for project-scoped queries
CREATE INDEX idx_audit_logs_project ON audit_logs(project_id, created_at DESC);

-- Add metadata column for additional context
ALTER TABLE audit_logs ADD COLUMN metadata JSONB DEFAULT '{}';
