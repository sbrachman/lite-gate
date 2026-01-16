-- Flag versions table for storing snapshots
CREATE TABLE flag_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    flag_id UUID NOT NULL REFERENCES flags(id) ON DELETE CASCADE,
    version INT NOT NULL,
    snapshot JSONB NOT NULL,
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    comment TEXT,
    UNIQUE(flag_id, version)
);

CREATE INDEX idx_flag_versions_flag ON flag_versions(flag_id, version DESC);
CREATE INDEX idx_flag_versions_created ON flag_versions(created_at DESC);
