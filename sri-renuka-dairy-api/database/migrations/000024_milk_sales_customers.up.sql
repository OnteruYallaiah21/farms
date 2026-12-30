INSERT INTO permissions (id, code, description) VALUES
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb030', 'sales.create', 'Record milk sales and manage buyers'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb031', 'sales.read', 'View milk sales and buyer list')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa1', id FROM permissions WHERE code IN ('sales.create', 'sales.read')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa2', id FROM permissions WHERE code IN ('sales.create', 'sales.read')
ON CONFLICT DO NOTHING;

CREATE TABLE milk_customers (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    name VARCHAR(200) NOT NULL,
    phone VARCHAR(30),
    customer_kind VARCHAR(40) NOT NULL DEFAULT 'HOUSEHOLD',
    notes VARCHAR(500),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    version INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT milk_customers_kind_chk CHECK (
        customer_kind IN ('HOUSEHOLD', 'DAIRY', 'COLLECTION_CENTRE', 'OTHER')
    )
);

CREATE INDEX milk_customers_farm_name_idx ON milk_customers (farm_id, name);

CREATE TABLE milk_sales (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    customer_id UUID NOT NULL REFERENCES milk_customers (id),
    farm_date DATE NOT NULL,
    quantity_litres NUMERIC(10, 3) NOT NULL,
    rate_per_litre_inr NUMERIC(10, 2) NOT NULL,
    total_inr NUMERIC(16, 2) NOT NULL,
    payment_method VARCHAR(20) NOT NULL,
    notes VARCHAR(500),
    recorded_by UUID NOT NULL REFERENCES users (id),
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    version INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT milk_sales_payment_chk CHECK (payment_method IN ('CASH', 'UPI', 'BANK')),
    CONSTRAINT milk_sales_qty_chk CHECK (quantity_litres > 0),
    CONSTRAINT milk_sales_rate_chk CHECK (rate_per_litre_inr > 0),
    CONSTRAINT milk_sales_total_chk CHECK (total_inr > 0)
);

CREATE INDEX milk_sales_farm_date_idx ON milk_sales (farm_id, farm_date DESC, recorded_at DESC);