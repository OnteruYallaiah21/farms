CREATE TABLE sheds (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    name VARCHAR(120) NOT NULL,
    kind VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT sheds_farm_name_unique UNIQUE (farm_id, name),
    CONSTRAINT sheds_kind_chk CHECK (kind IN ('SHED', 'PEN')),
    CONSTRAINT sheds_status_chk CHECK (status IN ('ACTIVE', 'INACTIVE'))
);

CREATE TABLE animals (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    animal_no VARCHAR(50) NOT NULL,
    ear_tag VARCHAR(80),
    name VARCHAR(120),
    species VARCHAR(20) NOT NULL,
    sex VARCHAR(20) NOT NULL,
    breed VARCHAR(80),
    life_stage VARCHAR(20) NOT NULL,
    dob DATE,
    age_years INTEGER,
    age_months INTEGER,
    age_as_of DATE,
    origin VARCHAR(20) NOT NULL,
    arrival_date DATE NOT NULL,
    dam_id UUID REFERENCES animals (id),
    shed_id UUID NOT NULL REFERENCES sheds (id),
    colour VARCHAR(80),
    marks VARCHAR(200),
    initial_weight_kg NUMERIC(14,3),
    milk_eligibility VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_by UUID,
    updated_at TIMESTAMPTZ,
    version INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT animals_farm_no_unique UNIQUE (farm_id, animal_no),
    CONSTRAINT animals_species_chk CHECK (species IN ('BUFFALO', 'CATTLE')),
    CONSTRAINT animals_sex_chk CHECK (sex IN ('FEMALE', 'MALE')),
    CONSTRAINT animals_life_stage_chk CHECK (life_stage IN ('CALF', 'GROWING', 'ADULT')),
    CONSTRAINT animals_origin_chk CHECK (origin IN ('PURCHASED', 'BORN_HERE', 'OPENING_HERD')),
    CONSTRAINT animals_eligibility_chk CHECK (milk_eligibility IN ('PENDING', 'ELIGIBLE', 'HELD')),
    CONSTRAINT animals_status_chk CHECK (status IN ('DRAFT', 'ACTIVE', 'EXITED'))
);

CREATE TABLE animal_purchases (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    animal_id UUID NOT NULL REFERENCES animals (id),
    seller_name VARCHAR(200) NOT NULL,
    seller_village VARCHAR(200),
    purchase_date DATE NOT NULL,
    price_inr NUMERIC(16,2) NOT NULL,
    invoice_no VARCHAR(80),
    version INTEGER NOT NULL DEFAULT 1,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT animal_purchases_animal_unique UNIQUE (animal_id),
    CONSTRAINT animal_purchases_price_chk CHECK (price_inr > 0)
);

CREATE TABLE animal_purchase_costs (
    id UUID PRIMARY KEY,
    purchase_id UUID NOT NULL REFERENCES animal_purchases (id),
    cost_type VARCHAR(30) NOT NULL,
    payee VARCHAR(200),
    amount_inr NUMERIC(16,2) NOT NULL,
    CONSTRAINT animal_purchase_costs_type_chk CHECK (cost_type IN ('TRANSPORT', 'COMMISSION', 'INSPECTION', 'OTHER')),
    CONSTRAINT animal_purchase_costs_amount_chk CHECK (amount_inr > 0)
);

CREATE TABLE animal_purchase_payments (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    purchase_id UUID NOT NULL REFERENCES animal_purchases (id),
    payee VARCHAR(200),
    amount_inr NUMERIC(16,2) NOT NULL,
    method VARCHAR(20) NOT NULL,
    reference VARCHAR(80),
    paid_at TIMESTAMPTZ NOT NULL,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT animal_purchase_payments_amount_chk CHECK (amount_inr > 0),
    CONSTRAINT animal_purchase_payments_method_chk CHECK (method IN ('CASH', 'UPI', 'BANK'))
);

CREATE INDEX sheds_farm_id_idx ON sheds (farm_id, status);
CREATE INDEX animals_farm_id_status_idx ON animals (farm_id, status);
CREATE INDEX animals_farm_shed_idx ON animals (farm_id, shed_id);
CREATE INDEX animal_purchases_farm_id_idx ON animal_purchases (farm_id);
CREATE INDEX animal_purchase_payments_purchase_idx ON animal_purchase_payments (purchase_id);
