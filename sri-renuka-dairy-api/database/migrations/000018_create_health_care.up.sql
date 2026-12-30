INSERT INTO permissions (id, code, description) VALUES
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb025', 'health.create', 'Raise health holds and milk restrictions'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb026', 'health.read', 'View health holds and treatment history'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb027', 'health.release', 'Release health holds with evidence'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb028', 'treatments.create', 'Record veterinary treatment and medicine'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb029', 'treatments.read', 'Read treatment history');

INSERT INTO role_permissions (role_id, permission_id)
SELECT 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa1', id FROM permissions
WHERE code IN ('health.create', 'health.read', 'health.release', 'treatments.create', 'treatments.read');

INSERT INTO role_permissions (role_id, permission_id)
SELECT 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa2', id FROM permissions
WHERE code IN ('health.create', 'health.read', 'health.release', 'treatments.create', 'treatments.read');

INSERT INTO role_permissions (role_id, permission_id)
SELECT 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa3', id FROM permissions
WHERE code IN ('health.create', 'health.read');

CREATE TABLE health_holds (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    animal_id UUID NOT NULL REFERENCES animals (id),
    restriction_kind VARCHAR(20) NOT NULL,
    reason VARCHAR(500) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    started_at TIMESTAMPTZ NOT NULL,
    released_at TIMESTAMPTZ,
    release_evidence VARCHAR(500),
    created_by UUID NOT NULL REFERENCES users (id),
    released_by UUID REFERENCES users (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    version INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT health_holds_kind_chk CHECK (restriction_kind IN ('MILK', 'MOVEMENT', 'GENERAL')),
    CONSTRAINT health_holds_status_chk CHECK (status IN ('ACTIVE', 'RELEASED')),
    CONSTRAINT health_holds_reason_chk CHECK (char_length(reason) >= 3),
    CONSTRAINT health_holds_release_chk CHECK (
        (status = 'ACTIVE' AND released_at IS NULL AND release_evidence IS NULL)
        OR (status = 'RELEASED' AND released_at IS NOT NULL AND char_length(release_evidence) >= 3)
    )
);

CREATE UNIQUE INDEX health_holds_one_active_per_kind_idx
    ON health_holds (farm_id, animal_id, restriction_kind)
    WHERE status = 'ACTIVE';

CREATE INDEX health_holds_farm_active_idx ON health_holds (farm_id, status, started_at DESC);
CREATE INDEX health_holds_animal_idx ON health_holds (animal_id, started_at DESC);

CREATE TABLE treatments (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    animal_id UUID NOT NULL REFERENCES animals (id),
    medicine VARCHAR(200) NOT NULL,
    dose NUMERIC(12, 3) NOT NULL,
    unit VARCHAR(40) NOT NULL,
    administered_at TIMESTAMPTZ NOT NULL,
    withdrawal_until TIMESTAMPTZ,
    notes VARCHAR(500),
    recorded_by UUID NOT NULL REFERENCES users (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    version INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT treatments_medicine_chk CHECK (char_length(medicine) >= 2),
    CONSTRAINT treatments_dose_chk CHECK (dose > 0)
);

CREATE INDEX treatments_farm_administered_idx ON treatments (farm_id, administered_at DESC);
CREATE INDEX treatments_animal_idx ON treatments (animal_id, administered_at DESC);