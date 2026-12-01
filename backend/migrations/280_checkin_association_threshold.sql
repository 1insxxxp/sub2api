-- Shared check-in association policy. Existing installations keep the
-- application defaults when these settings are absent during migration.
INSERT INTO settings (key, value)
VALUES
    ('account_risk_checkin_association_threshold', '2'),
    ('account_risk_checkin_association_require_browser', 'true')
ON CONFLICT (key) DO NOTHING;
