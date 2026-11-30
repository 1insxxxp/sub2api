-- Existing wallet balances have no reliable per-source allocation.
ALTER TABLE users ADD COLUMN online_principal NUMERIC(20,8) NOT NULL DEFAULT 0;
CREATE TABLE online_principal_cutover (
    singleton BOOLEAN PRIMARY KEY CHECK (singleton), starts_at TIMESTAMPTZ NOT NULL
);
INSERT INTO online_principal_cutover VALUES (TRUE, transaction_timestamp());

CREATE TABLE online_principal_refund_holds (
    order_id BIGINT PRIMARY KEY, user_id BIGINT NOT NULL, principal NUMERIC(20,8) NOT NULL
);

CREATE TABLE online_principal_recharges (
    order_id BIGINT PRIMARY KEY, user_id BIGINT NOT NULL, principal NUMERIC(20,8) NOT NULL
);

CREATE TABLE online_principal_allocations (
    api_key_id BIGINT NOT NULL, request_id TEXT NOT NULL, user_id BIGINT NOT NULL,
    amount NUMERIC(20,8) NOT NULL CHECK (amount > 0),
    PRIMARY KEY (api_key_id, request_id)
);

-- Every wallet writer, including admin adjustments, consumes non-principal first.
CREATE FUNCTION clamp_online_principal() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    NEW.online_principal := LEAST(GREATEST(NEW.online_principal,0), GREATEST(NEW.balance,0));
    RETURN NEW;
END $$;
CREATE TRIGGER clamp_online_principal_before_balance
BEFORE UPDATE OF balance, online_principal ON users FOR EACH ROW EXECUTE FUNCTION clamp_online_principal();

CREATE VIEW commission_funded_usage AS
SELECT ul.*, CASE WHEN ul.created_at < (SELECT starts_at FROM online_principal_cutover WHERE singleton)
    THEN ul.actual_cost ELSE LEAST(ul.actual_cost, COALESCE(a.amount,0)) END AS funded_cost
FROM usage_logs ul LEFT JOIN online_principal_allocations a
ON a.api_key_id=ul.api_key_id AND a.request_id=ul.request_id AND a.user_id=ul.user_id;
