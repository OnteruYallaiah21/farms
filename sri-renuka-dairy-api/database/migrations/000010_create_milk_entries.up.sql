CREATE TABLE milk_entries (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    animal_id UUID NOT NULL REFERENCES animals (id),
    farm_date DATE NOT NULL,
    session VARCHAR(20) NOT NULL,
    quantity_litres NUMERIC(14,3) NOT NULL,
    fat_percent NUMERIC(5,2) NOT NULL,
    feed_name VARCHAR(120) NOT NULL,
    feed_qty_kg NUMERIC(14,3) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'SUBMITTED',
    submitted_by UUID NOT NULL REFERENCES users (id),
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    version INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT milk_entries_session_chk CHECK (session IN ('MORNING', 'EVENING')),
    CONSTRAINT milk_entries_status_chk CHECK (status IN ('SUBMITTED')),
    CONSTRAINT milk_entries_quantity_chk CHECK (quantity_litres >= 0),
    CONSTRAINT milk_entries_fat_chk CHECK (fat_percent >= 0 AND fat_percent <= 20),
    CONSTRAINT milk_entries_feed_qty_chk CHECK (feed_qty_kg >= 0),
    CONSTRAINT milk_entries_animal_session_unique UNIQUE (farm_id, animal_id, farm_date, session)
);

CREATE INDEX milk_entries_farm_date_idx ON milk_entries (farm_id, farm_date DESC, animal_id);
CREATE INDEX milk_entries_animal_date_idx ON milk_entries (animal_id, farm_date DESC);
