-- Use a versioned key for the approved six-indicator policy.
INSERT INTO settings (key,value,updated_at) VALUES
 ('account_risk_checkin_association_threshold_v2','6',NOW())
ON CONFLICT (key) DO NOTHING;

-- Keep the category threshold readable by serving and rolled-back instances.
INSERT INTO settings (key,value,updated_at) VALUES
 ('account_risk_checkin_association_threshold','3',NOW())
ON CONFLICT (key) DO UPDATE SET value=EXCLUDED.value,updated_at=EXCLUDED.updated_at
WHERE settings.value IS NULL OR settings.value NOT IN ('1','2','3');

INSERT INTO settings (key,value,updated_at) VALUES
 ('account_risk_checkin_association_require_browser','false',NOW())
ON CONFLICT (key) DO UPDATE SET value=EXCLUDED.value,updated_at=EXCLUDED.updated_at;
