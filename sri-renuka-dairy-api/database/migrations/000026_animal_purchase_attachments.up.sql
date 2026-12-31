CREATE TABLE animal_purchase_attachments (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    purchase_id UUID NOT NULL REFERENCES animal_purchases (id) ON DELETE CASCADE,
    storage_key TEXT NOT NULL,
    media_type TEXT NOT NULL,
    original_name TEXT,
    size_bytes BIGINT NOT NULL,
    uploaded_by UUID REFERENCES users (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT animal_purchase_attachments_size_chk CHECK (size_bytes > 0)
);

CREATE INDEX animal_purchase_attachments_purchase_idx ON animal_purchase_attachments (purchase_id);
CREATE INDEX animal_purchase_attachments_farm_purchase_idx ON animal_purchase_attachments (farm_id, purchase_id);