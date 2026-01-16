-- Drop indexes
DROP INDEX IF EXISTS idx_audit_logs_user;
DROP INDEX IF EXISTS idx_audit_logs_created;
DROP INDEX IF EXISTS idx_audit_logs_entity;
DROP INDEX IF EXISTS idx_segment_rules_segment;
DROP INDEX IF EXISTS idx_segments_project;
DROP INDEX IF EXISTS idx_rules_priority;
DROP INDEX IF EXISTS idx_rules_env;
DROP INDEX IF EXISTS idx_rules_flag;
DROP INDEX IF EXISTS idx_flag_environments_env;
DROP INDEX IF EXISTS idx_flag_environments_flag;
DROP INDEX IF EXISTS idx_flag_variations_flag;
DROP INDEX IF EXISTS idx_flags_key;
DROP INDEX IF EXISTS idx_flags_project;
DROP INDEX IF EXISTS idx_environments_sdk_key;
DROP INDEX IF EXISTS idx_environments_project;

-- Drop tables in reverse order
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS rule_segments;
DROP TABLE IF EXISTS segment_rules;
DROP TABLE IF EXISTS segments;
DROP TABLE IF EXISTS rules;
DROP TABLE IF EXISTS flag_environments;
DROP TABLE IF EXISTS flag_variations;
DROP TABLE IF EXISTS flags;
DROP TABLE IF EXISTS environments;
DROP TABLE IF EXISTS projects;
