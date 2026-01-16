-- Add rollout percentage to flag_environments
-- This allows setting a flag-level percentage rollout independent of rules
ALTER TABLE flag_environments
ADD COLUMN rollout_percentage INT DEFAULT 100 CHECK (rollout_percentage >= 0 AND rollout_percentage <= 100);

-- Comment for clarity
COMMENT ON COLUMN flag_environments.rollout_percentage IS 'Percentage of users who see the flag as enabled (0-100). Applied before rule evaluation.';
