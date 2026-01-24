-- Migration: Add evaluation analytics tables
-- Tracks flag evaluations for usage insights

-- Table for storing evaluation events (append-only log)
CREATE TABLE evaluation_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    flag_id UUID NOT NULL REFERENCES flags(id) ON DELETE CASCADE,
    environment_id UUID NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    user_key VARCHAR(255) NOT NULL,
    variation_value JSONB NOT NULL,
    rule_id UUID REFERENCES rules(id) ON DELETE SET NULL,
    reason VARCHAR(50) NOT NULL, -- 'rule_match', 'default', 'rollout', 'disabled'
    evaluated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    -- Denormalized for faster queries
    flag_key VARCHAR(255) NOT NULL,
    environment_key VARCHAR(50) NOT NULL
);

-- Indexes for common query patterns
CREATE INDEX idx_evaluation_events_flag_id ON evaluation_events(flag_id);
CREATE INDEX idx_evaluation_events_environment_id ON evaluation_events(environment_id);
CREATE INDEX idx_evaluation_events_evaluated_at ON evaluation_events(evaluated_at);
CREATE INDEX idx_evaluation_events_flag_env_time ON evaluation_events(flag_id, environment_id, evaluated_at);
CREATE INDEX idx_evaluation_events_user_key ON evaluation_events(user_key);

-- Aggregated stats table for faster dashboard queries
CREATE TABLE evaluation_stats (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    flag_id UUID NOT NULL REFERENCES flags(id) ON DELETE CASCADE,
    environment_id UUID NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    period_start TIMESTAMP WITH TIME ZONE NOT NULL,
    period_type VARCHAR(10) NOT NULL, -- 'hour', 'day', 'week'
    total_evaluations BIGINT NOT NULL DEFAULT 0,
    unique_users BIGINT NOT NULL DEFAULT 0,
    variation_counts JSONB NOT NULL DEFAULT '{}', -- {"true": 100, "false": 50}
    reason_counts JSONB NOT NULL DEFAULT '{}', -- {"rule_match": 80, "default": 70}
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    UNIQUE(flag_id, environment_id, period_start, period_type)
);

CREATE INDEX idx_evaluation_stats_flag_env ON evaluation_stats(flag_id, environment_id);
CREATE INDEX idx_evaluation_stats_period ON evaluation_stats(period_start, period_type);

-- Comments for documentation
COMMENT ON TABLE evaluation_events IS 'Raw log of all flag evaluations for analytics';
COMMENT ON TABLE evaluation_stats IS 'Pre-aggregated evaluation statistics for dashboard performance';
COMMENT ON COLUMN evaluation_events.reason IS 'Why this variation was served: rule_match, default, rollout, disabled';
