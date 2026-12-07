ALTER TABLE payment_orders ADD COLUMN IF NOT EXISTS fulfillment_started_at timestamptz;

-- An older instance may still claim a lease while both versions are serving.
-- Give its claim the same fence as a new worker, including stale-lease takeover.
CREATE OR REPLACE FUNCTION payment_order_stamp_legacy_claim() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    NEW.fulfillment_started_at := NEW.updated_at;
    RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS payment_order_legacy_claim ON payment_orders;
CREATE TRIGGER payment_order_legacy_claim BEFORE UPDATE OF status ON payment_orders
FOR EACH ROW WHEN (
    NEW.status = 'RECHARGING'
    AND NEW.fulfillment_started_at IS NOT DISTINCT FROM OLD.fulfillment_started_at
)
EXECUTE FUNCTION payment_order_stamp_legacy_claim();
