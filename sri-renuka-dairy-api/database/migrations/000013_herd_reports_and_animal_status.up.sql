ALTER TABLE animals DROP CONSTRAINT IF EXISTS animals_status_chk;
ALTER TABLE animals ADD CONSTRAINT animals_status_chk CHECK (status IN ('DRAFT', 'ACTIVE', 'REPORTED', 'DEAD', 'EXITED'));

INSERT INTO permissions (id, code, description) VALUES
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb023', 'herd_reports.create', 'Report herd incidents, births, and deaths'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb024', 'herd_reports.read', 'Read herd incident, birth, and death reports');

INSERT INTO role_permissions (role_id, permission_id)
SELECT 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa1', id
FROM permissions
WHERE code IN ('herd_reports.create', 'herd_reports.read');

INSERT INTO role_permissions (role_id, permission_id)
SELECT 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa2', id
FROM permissions
WHERE code IN ('herd_reports.create', 'herd_reports.read');

INSERT INTO role_permissions (role_id, permission_id)
SELECT 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa3', id
FROM permissions
WHERE code IN ('herd_reports.create', 'herd_reports.read');

CREATE TABLE herd_reports (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    animal_id UUID NOT NULL REFERENCES animals (id),
    kind VARCHAR(20) NOT NULL,
    notes VARCHAR(500) NOT NULL,
    farm_date DATE NOT NULL,
    image_key VARCHAR(240) NOT NULL,
    image_content_type VARCHAR(80) NOT NULL,
    image_size_bytes INTEGER NOT NULL,
    reported_by UUID NOT NULL REFERENCES users (id),
    reported_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    version INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT herd_reports_kind_chk CHECK (kind IN ('INCIDENT', 'BIRTH', 'DEATH')),
    CONSTRAINT herd_reports_notes_chk CHECK (char_length(notes) >= 3),
    CONSTRAINT herd_reports_image_size_chk CHECK (image_size_bytes > 0)
);

CREATE INDEX herd_reports_farm_date_idx ON herd_reports (farm_id, farm_date DESC, reported_at DESC);
CREATE INDEX herd_reports_animal_idx ON herd_reports (animal_id, reported_at DESC);
