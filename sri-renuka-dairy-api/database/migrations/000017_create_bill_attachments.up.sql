CREATE TABLE bill_attachments (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    bill_id UUID NOT NULL REFERENCES operating_bills (id) ON DELETE CASCADE,
    revision INTEGER NOT NULL DEFAULT 1,
    storage_key TEXT NOT NULL,
    media_type VARCHAR(100) NOT NULL,
    original_name VARCHAR(255),
    size_bytes BIGINT NOT NULL,
    uploaded_by UUID NOT NULL REFERENCES users (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT bill_attachments_size_chk CHECK (size_bytes > 0)
);

CREATE INDEX bill_attachments_bill_idx ON bill_attachments (bill_id);
CREATE INDEX bill_attachments_farm_bill_idx ON bill_attachments (farm_id, bill_id);