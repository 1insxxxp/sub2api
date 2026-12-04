ALTER TABLE onsite_trial_applications
    ADD COLUMN IF NOT EXISTS risk_evidence JSONB NOT NULL DEFAULT '{}'::jsonb;
