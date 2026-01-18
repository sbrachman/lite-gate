-- Down migration: Restore variations (partial)
-- Note: Data will be lost, this just restores the schema
CREATE TABLE flag_variations (
    id UUID PRIMARY KEY,
    flag_id UUID REFERENCES flags(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    value JSONB NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

ALTER TABLE rules ADD COLUMN variation_id UUID REFERENCES flag_variations(id) ON DELETE SET NULL;
