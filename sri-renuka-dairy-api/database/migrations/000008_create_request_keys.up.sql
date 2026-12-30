CREATE TABLE request_keys (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    actor_id UUID NOT NULL REFERENCES users (id),
    request_key VARCHAR(120) NOT NULL,
    method VARCHAR(10) NOT NULL,
    path VARCHAR(200) NOT NULL,
    payload_hash CHAR(64) NOT NULL,
    response_status INTEGER,
    response_message VARCHAR(200),
    response_data JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    CONSTRAINT request_keys_farm_actor_key_unique UNIQUE (farm_id, actor_id, request_key),
    CONSTRAINT request_keys_key_chk CHECK (char_length(btrim(request_key)) BETWEEN 8 AND 120),
    CONSTRAINT request_keys_hash_chk CHECK (payload_hash ~ '^[a-f0-9]{64}$'),
    CONSTRAINT request_keys_status_chk CHECK (response_status IS NULL OR response_status BETWEEN 200 AND 299)
);

CREATE INDEX request_keys_farm_created_idx ON request_keys (farm_id, created_at DESC);
