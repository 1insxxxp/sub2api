CREATE TABLE IF NOT EXISTS invoice_applications (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    invoice_type TEXT NOT NULL DEFAULT 'ordinary' CHECK (invoice_type = 'ordinary'),
    title TEXT NOT NULL,
    taxpayer_id TEXT NOT NULL,
    invoice_item TEXT NOT NULL DEFAULT 'technical_service_fee',
    invoice_amount NUMERIC(20,2) NOT NULL CHECK (invoice_amount > 0),
    currency VARCHAR(3) NOT NULL,
    credited_amount NUMERIC(20,2) NOT NULL CHECK (credited_amount > 0),
    balance_deduction NUMERIC(20,4) NOT NULL CHECK (balance_deduction > 0),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'issued', 'rejected')),
    admin_note TEXT NOT NULL DEFAULT '',
    reviewed_by BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    reviewed_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_invoice_applications_user_created
    ON invoice_applications(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_invoice_applications_status_created
    ON invoice_applications(status, created_at DESC);

CREATE TABLE IF NOT EXISTS invoice_application_orders (
    invoice_application_id BIGINT NOT NULL REFERENCES invoice_applications(id) ON DELETE CASCADE,
    payment_order_id BIGINT NOT NULL REFERENCES payment_orders(id) ON DELETE RESTRICT,
    paid_amount NUMERIC(20,2) NOT NULL CHECK (paid_amount > 0),
    credited_amount NUMERIC(20,2) NOT NULL CHECK (credited_amount > 0),
    currency VARCHAR(3) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (invoice_application_id, payment_order_id)
);

CREATE INDEX IF NOT EXISTS idx_invoice_application_orders_order
    ON invoice_application_orders(payment_order_id, invoice_application_id);

ALTER TABLE payment_orders
    ADD COLUMN IF NOT EXISTS active_invoice_application_id BIGINT NULL;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'payment_orders_active_invoice_application_fk'
          AND conrelid = 'payment_orders'::regclass
    ) THEN
        ALTER TABLE payment_orders
            ADD CONSTRAINT payment_orders_active_invoice_application_fk
            FOREIGN KEY (active_invoice_application_id)
            REFERENCES invoice_applications(id) ON DELETE SET NULL;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_payment_orders_active_invoice
    ON payment_orders(active_invoice_application_id)
    WHERE active_invoice_application_id IS NOT NULL;

CREATE OR REPLACE FUNCTION prevent_refund_with_active_invoice() RETURNS trigger AS $$
BEGIN
    IF NEW.status IN ('REFUND_REQUESTED', 'REFUNDING', 'REFUND_PENDING', 'PARTIALLY_REFUNDED', 'REFUNDED')
       AND NEW.active_invoice_application_id IS NOT NULL THEN
        RAISE EXCEPTION 'payment order is attached to an active invoice application'
            USING ERRCODE = '23514', CONSTRAINT = 'payment_order_active_invoice_prevents_refund';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS payment_order_active_invoice_refund_guard ON payment_orders;
CREATE TRIGGER payment_order_active_invoice_refund_guard
    BEFORE UPDATE OF status ON payment_orders
    FOR EACH ROW EXECUTE FUNCTION prevent_refund_with_active_invoice();

CREATE TABLE IF NOT EXISTS invoice_balance_deductions (
    invoice_application_id BIGINT PRIMARY KEY REFERENCES invoice_applications(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    amount NUMERIC(20,4) NOT NULL CHECK (amount > 0),
    gift_deducted NUMERIC(20,8) NOT NULL CHECK (gift_deducted BETWEEN 0 AND amount),
    principal_deducted NUMERIC(20,8) NOT NULL CHECK (principal_deducted BETWEEN 0 AND amount),
    balance_before NUMERIC(20,8) NOT NULL,
    balance_after NUMERIC(20,8) NOT NULL,
    refunded_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS release_notes (
    id BIGSERIAL PRIMARY KEY,
    version TEXT NOT NULL,
    build_commit TEXT NOT NULL,
    title TEXT NOT NULL,
    content TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')),
    created_by BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    updated_by BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    published_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (version, build_commit)
);

CREATE INDEX IF NOT EXISTS idx_release_notes_published
    ON release_notes(published_at DESC, id DESC) WHERE status = 'published';
CREATE INDEX IF NOT EXISTS idx_release_notes_drafts
    ON release_notes(updated_at DESC, id DESC) WHERE status = 'draft';
