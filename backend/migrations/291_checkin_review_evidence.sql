ALTER TABLE checkin_browser_reviews
    ADD COLUMN IF NOT EXISTS risk_evidence JSONB NOT NULL DEFAULT '{}'::jsonb;
