ALTER TABLE checkin_browser_reviews
    ADD COLUMN trigger_reason TEXT NOT NULL DEFAULT 'browser',
    ADD COLUMN related_user_id BIGINT REFERENCES users(id) ON DELETE SET NULL;

CREATE INDEX checkin_browser_reviews_user_day_idx ON checkin_browser_reviews (user_id, checkin_date);

-- Invalid, local and shared carrier addresses cannot establish an IP risk signal.
CREATE FUNCTION account_risk_public_ip(value TEXT) RETURNS inet
LANGUAGE sql IMMUTABLE PARALLEL SAFE SET search_path = pg_catalog AS $$
    WITH parsed AS (
        SELECT CASE WHEN strpos(value,'/')=0 AND pg_input_is_valid(value,'inet') THEN value::inet END address
    ), normalized AS (
        SELECT CASE WHEN address <<= '::ffff:0:0/96'::inet
            THEN substring(host(address) FROM 8)::inet ELSE address END address FROM parsed
    )
    SELECT CASE WHEN NOT (address <<= ANY(ARRAY[
        '0.0.0.0/8','10.0.0.0/8','100.64.0.0/10','127.0.0.0/8','169.254.0.0/16',
        '172.16.0.0/12','192.168.0.0/16','224.0.0.0/4','240.0.0.0/4',
        '::/128','::1/128','fc00::/7','fe80::/10','ff00::/8'
    ]::inet[])) THEN address END FROM normalized
$$;
