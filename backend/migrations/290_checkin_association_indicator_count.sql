-- Switch the former category policy to the approved six-indicator policy.
INSERT INTO settings (key,value,updated_at) VALUES
 ('account_risk_checkin_association_threshold','6',NOW()),
 ('account_risk_checkin_association_require_browser','false',NOW())
ON CONFLICT (key) DO UPDATE SET value=EXCLUDED.value,updated_at=EXCLUDED.updated_at;
