CREATE TABLE audit_logs (
    id UUID PRIMARY KEY,
    farm_id UUID REFERENCES farms (id),
    user_id UUID,
    module VARCHAR(100) NOT NULL,
    action VARCHAR(100) NOT NULL,
    resource_type VARCHAR(100) NOT NULL,
    resource_id UUID,
    previous_values JSONB,
    updated_values JSONB,
    reason TEXT,
    request_id VARCHAR(64),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX audit_logs_farm_id_created_at_idx ON audit_logs (farm_id, created_at DESC);
