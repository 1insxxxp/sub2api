INSERT INTO settings (key,value,updated_at) VALUES
    ('account_risk_checkin_association_threshold','2',NOW()),
    ('account_risk_checkin_association_require_browser','true',NOW())
ON CONFLICT (key) DO NOTHING;
