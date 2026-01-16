-- Revert organization_id to nullable
ALTER TABLE projects ALTER COLUMN organization_id DROP NOT NULL;

-- Remove the backfilled organizations and assignments
-- Note: Cannot fully reverse as organization_members records are auto-created
-- This is an informational migration - manual cleanup may be required
DELETE FROM organization_members;
DELETE FROM organizations WHERE is_personal = true;
