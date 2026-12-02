ALTER TABLE channel_model_pricing
    ADD COLUMN IF NOT EXISTS price_multiplier NUMERIC
    CHECK (price_multiplier > 0 AND price_multiplier < 'Infinity'::numeric);

ALTER TABLE channel_account_stats_model_pricing
    ADD COLUMN IF NOT EXISTS price_multiplier NUMERIC
    CHECK (price_multiplier > 0 AND price_multiplier < 'Infinity'::numeric);

COMMENT ON COLUMN channel_model_pricing.price_multiplier IS
    'Multiplier for all model unit prices; NULL means 1';
COMMENT ON COLUMN channel_account_stats_model_pricing.price_multiplier IS
    'Multiplier for all account-statistics model unit prices; NULL means 1';
