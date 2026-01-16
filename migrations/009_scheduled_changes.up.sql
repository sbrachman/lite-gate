-- Scheduled changes table for flag scheduling
CREATE TABLE scheduled_changes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    flag_id UUID NOT NULL REFERENCES flags(id) ON DELETE CASCADE,
    environment_id UUID NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    change_type VARCHAR(50) NOT NULL, -- 'enable', 'disable', 'rollout'
    change_value JSONB, -- For rollout: {"percentage": 50}
    scheduled_at TIMESTAMPTZ NOT NULL,
    executed_at TIMESTAMPTZ,
    status VARCHAR(20) NOT NULL DEFAULT 'pending', -- 'pending', 'executed', 'cancelled', 'failed'
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    error_message TEXT
);

CREATE INDEX idx_scheduled_changes_pending ON scheduled_changes(scheduled_at) WHERE status = 'pending';
CREATE INDEX idx_scheduled_changes_flag ON scheduled_changes(flag_id, environment_id);
