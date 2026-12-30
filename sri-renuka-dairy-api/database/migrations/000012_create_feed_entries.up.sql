INSERT INTO permissions (id, code, description) VALUES
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb021', 'feed.create', 'Enter animal feeding'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb022', 'feed.read', 'Read feeding records');

INSERT INTO role_permissions (role_id, permission_id)
SELECT 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa1', id
FROM permissions
WHERE code IN ('feed.create', 'feed.read');

INSERT INTO role_permissions (role_id, permission_id)
SELECT 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa2', id
FROM permissions
WHERE code IN ('feed.create', 'feed.read');

INSERT INTO role_permissions (role_id, permission_id)
SELECT 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa3', id
FROM permissions
WHERE code IN ('feed.create', 'feed.read');

ALTER TABLE milk_entries DROP CONSTRAINT IF EXISTS milk_entries_submit_fields_chk;
ALTER TABLE milk_entries ADD CONSTRAINT milk_entries_submit_fields_chk CHECK (
    status = 'STARTED'
    OR (
        submitted_by IS NOT NULL
        AND submitted_at IS NOT NULL
        AND collected_at IS NOT NULL
        AND quantity_litres IS NOT NULL
        AND fat_percent IS NOT NULL
    )
);

CREATE TABLE feed_entries (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    animal_id UUID NOT NULL REFERENCES animals (id),
    farm_date DATE NOT NULL,
    session VARCHAR(20) NOT NULL,
    feed_type VARCHAR(30) NOT NULL,
    feed_name VARCHAR(120) NOT NULL,
    quantity_kg NUMERIC(14,3) NOT NULL,
    leftover_kg NUMERIC(14,3),
    notes VARCHAR(240),
    status VARCHAR(20) NOT NULL DEFAULT 'SUBMITTED',
    submitted_by UUID NOT NULL REFERENCES users (id),
    fed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    version INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT feed_entries_session_chk CHECK (session IN ('MORNING', 'EVENING')),
    CONSTRAINT feed_entries_type_chk CHECK (feed_type IN ('DRY_FODDER', 'GREEN_FODDER', 'CONCENTRATE', 'MINERAL_MIX', 'OTHER')),
    CONSTRAINT feed_entries_status_chk CHECK (status IN ('SUBMITTED')),
    CONSTRAINT feed_entries_quantity_chk CHECK (quantity_kg >= 0),
    CONSTRAINT feed_entries_leftover_chk CHECK (leftover_kg IS NULL OR leftover_kg >= 0),
    CONSTRAINT feed_entries_animal_session_type_unique UNIQUE (farm_id, animal_id, farm_date, session, feed_type)
);

CREATE INDEX feed_entries_farm_date_idx ON feed_entries (farm_id, farm_date DESC, animal_id);
CREATE INDEX feed_entries_animal_date_idx ON feed_entries (animal_id, farm_date DESC);
