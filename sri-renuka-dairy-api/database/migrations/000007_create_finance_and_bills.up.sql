CREATE TABLE financial_entries (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    entry_date DATE NOT NULL,
    category VARCHAR(30) NOT NULL,
    description VARCHAR(300) NOT NULL,
    amount_inr NUMERIC(16,2) NOT NULL,
    method VARCHAR(20) NOT NULL,
    reference VARCHAR(80),
    payee VARCHAR(200),
    notes VARCHAR(500),
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    version INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT financial_entries_amount_chk CHECK (amount_inr > 0),
    CONSTRAINT financial_entries_category_chk CHECK (category IN ('FEED', 'MEDICAL', 'SUPPLY', 'SALARY', 'SALE', 'PAYMENT', 'OTHER')),
    CONSTRAINT financial_entries_method_chk CHECK (method IN ('CASH', 'UPI', 'BANK'))
);

CREATE TABLE operating_bills (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    vendor_name VARCHAR(200) NOT NULL,
    bill_date DATE NOT NULL,
    invoice_no VARCHAR(80),
    category VARCHAR(30) NOT NULL,
    description VARCHAR(300) NOT NULL,
    total_inr NUMERIC(16,2) NOT NULL,
    paid_inr NUMERIC(16,2) NOT NULL DEFAULT 0,
    method VARCHAR(20),
    receipt_ref VARCHAR(80),
    notes VARCHAR(500),
    status VARCHAR(20) NOT NULL DEFAULT 'DRAFT',
    submitted_by UUID,
    submitted_at TIMESTAMPTZ,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ,
    version INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT operating_bills_total_chk CHECK (total_inr > 0),
    CONSTRAINT operating_bills_paid_chk CHECK (paid_inr >= 0),
    CONSTRAINT operating_bills_category_chk CHECK (category IN ('FEED', 'MEDICAL', 'SUPPLY', 'MAINTENANCE', 'OTHER')),
    CONSTRAINT operating_bills_status_chk CHECK (status IN ('DRAFT', 'SUBMITTED', 'APPROVED', 'RETURNED', 'REJECTED')),
    CONSTRAINT operating_bills_method_chk CHECK (method IS NULL OR method IN ('CASH', 'UPI', 'BANK'))
);

CREATE TABLE bill_decisions (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    bill_id UUID NOT NULL REFERENCES operating_bills (id),
    admin_id UUID NOT NULL,
    outcome VARCHAR(20) NOT NULL,
    comment VARCHAR(500) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT bill_decisions_outcome_chk CHECK (outcome IN ('APPROVED', 'RETURNED', 'REJECTED')),
    CONSTRAINT bill_decisions_comment_chk CHECK (LENGTH(TRIM(comment)) >= 3)
);

CREATE INDEX financial_entries_farm_date_idx ON financial_entries (farm_id, entry_date DESC);
CREATE INDEX operating_bills_farm_status_idx ON operating_bills (farm_id, status);
CREATE INDEX bill_decisions_bill_id_idx ON bill_decisions (bill_id, created_at);
