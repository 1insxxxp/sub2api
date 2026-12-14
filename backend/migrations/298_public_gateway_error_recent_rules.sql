-- Append new cases to saved policies without replacing operator rules or fallbacks.
DO $$
DECLARE
    v_raw text;
    v_doc jsonb;
    v_rules jsonb;
    v_added jsonb;
    v_rule jsonb;
    v_priority integer;
    v_anchor_priority integer;
    v_anchor_id text;
BEGIN
    SELECT value INTO v_raw FROM settings
    WHERE key = 'public_gateway_error_settings' FOR UPDATE;
    IF v_raw IS NULL OR btrim(v_raw) = '' THEN
        RETURN;
    END IF;
    BEGIN
        v_doc := v_raw::jsonb;
    EXCEPTION WHEN invalid_text_representation THEN
        RETURN;
    END;
    IF jsonb_typeof(v_doc) IS DISTINCT FROM 'object'
        OR jsonb_typeof(v_doc->'rules') IS DISTINCT FROM 'array' THEN
        RETURN;
    END IF;
    v_rules := v_doc->'rules';
    SELECT COALESCE(jsonb_agg(candidate ORDER BY ordinal), '[]'::jsonb)
    INTO v_added
    FROM jsonb_array_elements($rules$[
      {"id":"upstream_resource_exhausted","name":"上游资源不足或触发配额限制，请稍后重试。","enabled":true,"priority":0,"upstream_statuses":[400,429],"pattern":"(?i)(?:resource(?: has been)? exhausted|resource_exhausted)","status":503,"code":"upstream_resource_exhausted","message":"上游资源不足或触发配额限制，请稍后重试。"},
      {"id":"upstream_balance_depleted","name":"上游可用额度不足，请稍后重试或联系支持。","enabled":true,"priority":0,"upstream_statuses":[402,403,429],"pattern":"(?i)(?:insufficient_user_quota|insufficient (?:account )?balance|用户额度不足|余额不足|quota (?:is )?(?:exhausted|depleted))","status":503,"code":"upstream_balance_depleted","message":"上游可用额度不足，请稍后重试或联系支持。"},
      {"id":"upstream_busy","name":"上游当前请求较多，请稍后重试。","enabled":true,"priority":0,"upstream_statuses":[429],"pattern":"(?i)(?:service is busy|当前请求较多|all credentials .{0,256}cooling down)","status":503,"code":"upstream_busy","message":"上游当前请求较多，请稍后重试。"},
      {"id":"upstream_channels_unavailable","name":"上游暂无可用服务，请稍后重试。","enabled":true,"priority":0,"upstream_statuses":[503],"pattern":"(?i)(?:no available channels?|auth_unavailable|no (?:auth|credentials) available)","status":503,"code":"upstream_channels_unavailable","message":"上游暂无可用服务，请稍后重试。"},
      {"id":"upstream_cpu_overloaded","name":"上游服务负载过高，请稍后重试。","enabled":true,"priority":0,"upstream_statuses":[503,529],"pattern":"(?i)(?:system cpu overloaded|cpu (?:is )?overloaded)","status":503,"code":"upstream_cpu_overloaded","message":"上游服务负载过高，请稍后重试。"},
      {"id":"upstream_stream_interrupted","name":"上游生成中断，请重试。如持续出现，请联系支持。","enabled":true,"priority":0,"upstream_statuses":[502],"pattern":"(?i)(?:http/2 stream (?:failed|error)|stream ended before completion|incomplete_stream)","status":502,"code":"upstream_stream_interrupted","message":"上游生成中断，请重试。如持续出现，请联系支持。"},
      {"id":"upstream_edge_timeout","name":"上游连接超时，请稍后重试。","enabled":true,"priority":0,"upstream_statuses":[522,524],"pattern":"(?i)(?:time.?out|timed out|error code[:= ]+(?:522|524))","status":504,"code":"upstream_edge_timeout","message":"上游连接超时，请稍后重试。"},
      {"id":"upstream_account_unavailable","name":"上游账号暂不可用，请稍后重试或联系支持。","enabled":true,"priority":0,"upstream_statuses":[400,403,502],"pattern":"(?i)(?:service has been disabled in this account|terms of use violation|account (?:is )?(?:disabled|suspended|deactivated))","status":502,"code":"upstream_account_unavailable","message":"上游账号暂不可用，请稍后重试或联系支持。"}
    ]$rules$::jsonb) WITH ORDINALITY AS additions(candidate, ordinal)
    WHERE NOT EXISTS (
        SELECT 1 FROM jsonb_array_elements(v_rules) existing
        WHERE existing->>'id' = candidate->>'id'
    );
    IF jsonb_array_length(v_added) = 0 THEN
        RETURN;
    END IF;
    IF jsonb_array_length(v_rules) + jsonb_array_length(v_added) > 100 THEN
        RAISE WARNING 'Public gateway error rules unchanged: insufficient rule capacity';
        RETURN;
    END IF;
    BEGIN
        SELECT COALESCE(MAX((existing->>'priority')::integer), 0)
        INTO v_priority FROM jsonb_array_elements(v_rules) existing;
    EXCEPTION WHEN invalid_text_representation OR numeric_value_out_of_range THEN
        RETURN;
    END;
    IF v_priority > 1000000 - jsonb_array_length(v_added) THEN
        RAISE WARNING 'Public gateway error rules unchanged: priority limit reached';
        RETURN;
    END IF;
    FOR v_rule IN SELECT jsonb_array_elements(v_added) LOOP
        v_anchor_id := CASE v_rule->>'id'
            WHEN 'upstream_account_unavailable' THEN 'service_unavailable'
            WHEN 'upstream_balance_depleted' THEN 'upstream_insufficient_balance'
            ELSE NULL
        END;
        v_anchor_priority := NULL;
        IF v_anchor_id IS NOT NULL THEN
            SELECT (existing->>'priority')::integer INTO v_anchor_priority
            FROM jsonb_array_elements(v_rules) existing
            WHERE existing->>'id' = v_anchor_id
            LIMIT 1;
        END IF;
        IF v_anchor_priority IS NOT NULL THEN
            v_rule := jsonb_set(v_rule, '{priority}', to_jsonb(v_anchor_priority));
            SELECT COALESCE(jsonb_agg(item ORDER BY ordinal, position), '[]'::jsonb)
            INTO v_rules
            FROM (
                SELECT existing.ordinal, 0 AS position, v_rule AS item
                FROM jsonb_array_elements(v_rules) WITH ORDINALITY AS existing(rule, ordinal)
                WHERE existing.rule->>'id' = v_anchor_id
                UNION ALL
                SELECT existing.ordinal, 1 AS position, existing.rule AS item
                FROM jsonb_array_elements(v_rules) WITH ORDINALITY AS existing(rule, ordinal)
            ) reordered;
        ELSE
            v_priority := v_priority + 1;
            v_rules := v_rules || jsonb_build_array(jsonb_set(v_rule, '{priority}', to_jsonb(v_priority)));
        END IF;
    END LOOP;
    UPDATE settings
    SET value = jsonb_set(v_doc, '{rules}', v_rules)::text, updated_at = NOW()
    WHERE key = 'public_gateway_error_settings';
END $$;
