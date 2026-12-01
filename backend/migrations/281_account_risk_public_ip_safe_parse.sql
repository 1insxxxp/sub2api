-- Keep validation and casts sequential: SQL-function inlining can evaluate an
-- invalid inet cast in an otherwise unreachable normalization branch.
CREATE OR REPLACE FUNCTION account_risk_public_ip(value TEXT) RETURNS inet
LANGUAGE plpgsql IMMUTABLE PARALLEL SAFE SET search_path = pg_catalog AS $$
DECLARE
    address inet;
BEGIN
    IF value IS NULL OR strpos(value,'/')<>0 OR NOT pg_input_is_valid(value,'inet') THEN
        RETURN NULL;
    END IF;
    address := value::inet;
    IF address <<= '::ffff:0:0/96'::inet THEN
        address := substring(host(address) FROM 8)::inet;
    END IF;
    IF address <<= ANY(ARRAY[
        '0.0.0.0/8','10.0.0.0/8','100.64.0.0/10','127.0.0.0/8','169.254.0.0/16',
        '172.16.0.0/12','192.168.0.0/16','224.0.0.0/4','240.0.0.0/4',
        '::/128','::1/128','fc00::/7','fe80::/10','ff00::/8'
    ]::inet[]) THEN
        RETURN NULL;
    END IF;
    RETURN address;
END
$$;
