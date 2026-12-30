CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE farms (
    id UUID PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    code VARCHAR(50) NOT NULL,
    timezone VARCHAR(64) NOT NULL DEFAULT 'Asia/Kolkata',
    status VARCHAR(50) NOT NULL,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_by UUID,
    updated_at TIMESTAMPTZ,
    version INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT farms_code_unique UNIQUE (code),
    CONSTRAINT farms_status_chk CHECK (status IN ('ACTIVE', 'INACTIVE'))
);
