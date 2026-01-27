-- Migration: Analytics Aggregation
-- Replaces raw evaluation_events with pre-aggregated summaries for better performance

-- Drop old analytics tables
DROP TABLE IF EXISTS evaluation_stats;
DROP TABLE IF EXISTS evaluation_events;

-- Create aggregated summaries table
CREATE TABLE evaluation_summaries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    flag_id UUID NOT NULL REFERENCES flags(id) ON DELETE CASCADE,
    environment_id UUID NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    period_start TIMESTAMPTZ NOT NULL,
    period_type VARCHAR(10) NOT NULL CHECK (period_type IN ('hour', 'day')),
    total_evaluations BIGINT NOT NULL DEFAULT 0,
    unique_users BIGINT NOT NULL DEFAULT 0,
    variation_counts JSONB NOT NULL DEFAULT '{}',
    reason_counts JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(flag_id, environment_id, period_start, period_type)
);

CREATE INDEX idx_evaluation_summaries_flag_env ON evaluation_summaries(flag_id, environment_id);
CREATE INDEX idx_evaluation_summaries_period ON evaluation_summaries(period_start, period_type);
CREATE INDEX idx_evaluation_summaries_flag_period ON evaluation_summaries(flag_id, period_start DESC);
CREATE INDEX idx_evaluation_summaries_env_period ON evaluation_summaries(environment_id, period_start DESC);
