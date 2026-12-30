CREATE TABLE users (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    username VARCHAR(100) NOT NULL,
    password_hash TEXT NOT NULL,
    display_name VARCHAR(200) NOT NULL,
    status VARCHAR(50) NOT NULL,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_by UUID,
    updated_at TIMESTAMPTZ,
    version INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT users_username_unique UNIQUE (username),
    CONSTRAINT users_status_chk CHECK (status IN ('ACTIVE', 'DISABLED'))
);

CREATE TABLE user_roles (
    user_id UUID NOT NULL REFERENCES users (id),
    role_id UUID NOT NULL REFERENCES roles (id),
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE user_farm_memberships (
    user_id UUID NOT NULL REFERENCES users (id),
    farm_id UUID NOT NULL REFERENCES farms (id),
    PRIMARY KEY (user_id, farm_id)
);

CREATE INDEX users_farm_id_idx ON users (farm_id);
CREATE INDEX user_farm_memberships_farm_id_idx ON user_farm_memberships (farm_id);
