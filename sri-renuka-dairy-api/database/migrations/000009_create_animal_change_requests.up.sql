CREATE TABLE animal_change_requests (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    animal_id UUID NOT NULL REFERENCES animals (id),
    requested_by UUID NOT NULL REFERENCES users (id),
    kind VARCHAR(20) NOT NULL DEFAULT 'CORRECTION',
    reason VARCHAR(500) NOT NULL,
    current_snapshot JSONB NOT NULL,
    proposed_value JSONB NOT NULL,
    animal_version INTEGER NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    decided_by UUID REFERENCES users (id),
    decision_comment VARCHAR(500),
    decided_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    version INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT animal_change_requests_kind_chk CHECK (kind IN ('CORRECTION')),
    CONSTRAINT animal_change_requests_status_chk CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED')),
    CONSTRAINT animal_change_requests_reason_chk CHECK (LENGTH(TRIM(reason)) >= 3)
);

CREATE UNIQUE INDEX animal_change_requests_pending_animal_idx
    ON animal_change_requests (animal_id)
    WHERE status = 'PENDING';

CREATE INDEX animal_change_requests_farm_status_idx
    ON animal_change_requests (farm_id, status, created_at DESC);
