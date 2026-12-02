WITH active_users AS MATERIALIZED (
    SELECT id,email,registration_ip,registration_user_agent,created_at,last_login_ip,last_login_user_agent,last_login_at
    FROM users WHERE deleted_at IS NULL
), signals(user_id,kind,value,reason,first_seen,last_seen) AS (
    SELECT id,'ip',registration_ip,'registration_ip',created_at,created_at FROM active_users
      WHERE registration_ip<>'' AND created_at >= $1
    UNION ALL SELECT id,'ip',last_login_ip,'login_ip',last_login_at,last_login_at FROM active_users
      WHERE last_login_ip<>'' AND last_login_at >= $1
    UNION ALL SELECT user_id,'ip',client_ip,'payment_ip',MIN(created_at),MAX(created_at) FROM payment_orders
      WHERE client_ip<>'' AND created_at >= $1 GROUP BY user_id,client_ip
    UNION ALL SELECT user_id,'ip',ip_address,'usage_ip',MIN(first_seen_at),MAX(last_seen_at) FROM account_risk_usage_ips
      WHERE bucket >= date_trunc('hour',$2::timestamptz) AND last_seen_at >= $2 GROUP BY user_id,ip_address
    UNION ALL SELECT e.user_id,s.kind,s.value,s.reason,MIN(e.created_at),MAX(e.created_at)
      FROM account_risk_events e CROSS JOIN LATERAL (VALUES
        ('browser',e.browser_hash,'browser'),
        ('ip',e.ip_address,CASE e.event_type WHEN 'register' THEN 'registration_ip' WHEN 'login' THEN 'login_ip' ELSE 'checkin_ip' END)
      ) s(kind,value,reason)
      WHERE s.value<>'' AND e.created_at >= $1 GROUP BY e.user_id,s.kind,s.value,s.reason
), parsed_ips AS MATERIALIZED (
    SELECT value,CASE WHEN pg_input_is_valid(value,'inet') AND strpos(value,'/')=0 THEN value::inet END AS address
    FROM (SELECT DISTINCT value FROM signals WHERE kind='ip') ip_values
), normalized_ips AS (
    -- IPv4-mapped IPv6 must obey the same exclusions as ordinary IPv4.
    SELECT value,CASE WHEN address <<= '::ffff:0:0/96'::inet THEN substring(host(address) FROM 8)::inet ELSE address END AS address
    FROM parsed_ips
), usable_ips AS MATERIALIZED (
    SELECT value,host(address) normalized FROM normalized_ips
    WHERE address IS NOT NULL AND NOT (address <<= ANY(ARRAY[
        '0.0.0.0/8','10.0.0.0/8','100.64.0.0/10','127.0.0.0/8','169.254.0.0/16',
        '172.16.0.0/12','192.168.0.0/16','224.0.0.0/4','240.0.0.0/4',
        '::/128','::1/128','fc00::/7','fe80::/10','ff00::/8'
    ]::inet[]))
), points AS MATERIALIZED (
    SELECT s.user_id,kind,COALESCE(ip.normalized,s.value) value,reason,MIN(first_seen) first_seen,MAX(last_seen) last_seen,
           (strpos(lower(u.email),lower($3))>0 OR $3='') AS searched,
           ($11='' OR lower(u.email)=lower($11)) AS focused
    FROM signals s JOIN active_users u ON u.id=s.user_id LEFT JOIN usable_ips ip ON s.kind='ip' AND ip.value=s.value
    WHERE s.kind<>'ip' OR ip.value IS NOT NULL
    GROUP BY s.user_id,u.email,kind,COALESCE(ip.normalized,s.value),reason
), reason_flags(reason,flag) AS (
    VALUES ('registration_ip',1),('login_ip',2),('payment_ip',4),('usage_ip',8),('checkin_ip',16),('browser',32),('invitation',64),('common_inviter',128)
), nodes AS MATERIALIZED (
    SELECT user_id,kind,value,bit_or(flag) reason_mask,MIN(first_seen) first_seen,MAX(last_seen) last_seen,bool_or(searched) searched,bool_or(focused) focused
    FROM points JOIN reason_flags USING (reason) GROUP BY user_id,kind,value
), signal_sizes AS (
    SELECT kind,value,COUNT(*) users FROM nodes GROUP BY kind,value
), user_signal_bounds AS (
    SELECT user_id,COUNT(*) FILTER (WHERE kind='ip') +
      CASE WHEN bool_or(kind='browser') THEN 1 ELSE 0 END + 1 potential_count
    FROM nodes GROUP BY user_id
), candidates AS MATERIALIZED (
    -- Prune shared exits before joining pairs to avoid quadratic proxy fanout.
    SELECT n.* FROM nodes n JOIN signal_sizes s USING (kind,value) JOIN user_signal_bounds bounds USING (user_id)
    WHERE $10::boolean OR n.kind='browser' OR (s.users<=10 AND n.last_seen-n.first_seen>=interval '24 hours') OR bounds.potential_count >= $13
), anchors AS MATERIALIZED (
    SELECT * FROM candidates WHERE CASE WHEN $11='' THEN searched ELSE focused END
), eligible_points AS (
    SELECT p.* FROM points p JOIN candidates c USING (user_id,kind,value)
), inviter_sizes AS MATERIALIZED (
 SELECT inviter_id,COUNT(*) users FROM user_affiliates WHERE inviter_id IS NOT NULL GROUP BY inviter_id
), matches AS (
    SELECT LEAST(a.user_id,b.user_id) AS a,GREATEST(a.user_id,b.user_id) AS b,a.reason_mask | b.reason_mask AS reason_mask,
           GREATEST(a.last_seen,b.last_seen) AS last_seen,CASE WHEN a.kind='ip' THEN a.value END shared_ip
    FROM anchors a JOIN candidates b ON a.kind=b.kind AND a.value=b.value AND a.user_id<>b.user_id
    WHERE (a.searched OR b.searched)
      AND (CASE WHEN $11='' THEN NOT b.searched ELSE NOT b.focused END OR a.user_id<b.user_id)
    UNION ALL
    SELECT LEAST(inviter.id,invitee.id),GREATEST(inviter.id,invitee.id),64,aff.created_at,NULL::text
    FROM user_affiliates aff JOIN active_users inviter ON inviter.id=aff.inviter_id JOIN active_users invitee ON invitee.id=aff.user_id
    WHERE inviter.id<>invitee.id
      AND ($3='' OR strpos(lower(inviter.email),lower($3))>0 OR strpos(lower(invitee.email),lower($3))>0)
      AND ($11='' OR lower(inviter.email)=lower($11) OR lower(invitee.email)=lower($11))
    UNION ALL
    SELECT LEAST(x.user_id,y.user_id),GREATEST(x.user_id,y.user_id),128,GREATEST(x.created_at,y.created_at),NULL::text
    FROM user_affiliates x JOIN user_affiliates y ON x.inviter_id=y.inviter_id AND x.user_id<y.user_id
    JOIN active_users u ON u.id=x.user_id JOIN active_users v ON v.id=y.user_id
 JOIN inviter_sizes size ON size.inviter_id=x.inviter_id
    WHERE x.inviter_id IS NOT NULL AND x.inviter_id<>x.user_id AND y.inviter_id<>y.user_id
      AND ($10::boolean OR size.users<=10 OR $3<>'' OR $11<>'')
      AND ($3='' OR strpos(lower(u.email),lower($3))>0 OR strpos(lower(v.email),lower($3))>0)
      AND ($11='' OR lower(u.email)=lower($11) OR lower(v.email)=lower($11))
), aggregated_pairs AS (
    SELECT a,b,bit_or(reason_mask) reason_mask,MAX(last_seen) last_seen,COALESCE(array_agg(DISTINCT shared_ip ORDER BY shared_ip) FILTER (WHERE shared_ip IS NOT NULL),ARRAY[]::text[]) ips
    FROM matches GROUP BY a,b
), enriched_pairs AS (
 SELECT p.a,p.b,p.last_seen,p.ips,p.reason_mask | CASE WHEN NOT $10::boolean AND EXISTS (
  SELECT 1 FROM user_affiliates x JOIN user_affiliates y ON y.inviter_id=x.inviter_id
  WHERE x.user_id=p.a AND y.user_id=p.b AND x.inviter_id IS NOT NULL
    AND x.inviter_id<>x.user_id AND y.inviter_id<>y.user_id
 ) THEN 128 ELSE 0 END reason_mask FROM aggregated_pairs p
), scored_pairs AS (
 SELECT p.*,shared.ips shared_ips,
  cardinality(shared.ips) + CASE WHEN reason_mask & 32<>0 THEN 1 ELSE 0 END +
  CASE WHEN reason_mask & 192<>0 THEN 1 ELSE 0 END indicator_count
 FROM enriched_pairs p
 CROSS JOIN LATERAL (SELECT CASE WHEN $10::boolean THEN p.ips ELSE ARRAY(SELECT DISTINCT a.value FROM nodes a JOIN nodes b ON b.kind=a.kind AND b.value=a.value
 WHERE a.user_id=p.a AND b.user_id=p.b AND a.kind='ip' ORDER BY a.value) END ips) shared
), pairs AS (
 SELECT p.*,indicator_count >= $13 high_risk FROM scored_pairs p
), review_peers AS (
    SELECT r.*,CASE WHEN r.trigger_reason='browser' THEN COALESCE(r.related_user_id,c.user_id) ELSE r.related_user_id END peer_id
    FROM checkin_browser_reviews r LEFT JOIN checkin_browser_claims c USING (checkin_date,browser_hash)
    WHERE r.created_at >= $1
), reviews AS (
    SELECT DISTINCT ON (LEAST(peer_id,user_id),GREATEST(peer_id,user_id))
        LEAST(peer_id,user_id) a,GREATEST(peer_id,user_id) b,status
    FROM review_peers WHERE peer_id IS NOT NULL AND peer_id<>user_id
    ORDER BY 1,2,created_at DESC,checkin_date DESC,browser_hash
), filtered AS MATERIALIZED (
    -- Keep the full candidate set compact. Evidence and display fields belong
    -- to the selected page, especially when many users share a proxy IP.
    SELECT p.a,p.b,p.last_seen,p.high_risk,p.indicator_count,p.shared_ips FROM pairs p LEFT JOIN reviews ON $5<>'' AND reviews.a=p.a AND reviews.b=p.b
    WHERE ($4='' OR reason_mask & (SELECT flag FROM reason_flags WHERE reason=$4)<>0) AND ($5='' OR $5=COALESCE(reviews.status,'none'))
      AND ($6::timestamptz IS NULL OR last_seen >= $6) AND ($7::timestamptz IS NULL OR last_seen < $7)
      AND ($12::boolean IS NULL OR p.high_risk=$12)
), page AS (
    SELECT * FROM filtered ORDER BY last_seen DESC,a,b LIMIT $8 OFFSET $9
), page_matches AS (
    SELECT p.a,p.b,matched.reason,GREATEST(a.first_seen,b.first_seen) first_seen,GREATEST(a.last_seen,b.last_seen) last_seen
    FROM page p JOIN eligible_points a ON a.user_id=p.a JOIN eligible_points b ON b.user_id=p.b AND a.kind=b.kind AND a.value=b.value
    CROSS JOIN LATERAL (VALUES(a.reason),(b.reason)) matched(reason)
    UNION ALL
    SELECT p.a,p.b,'invitation',aff.created_at,aff.created_at FROM page p JOIN user_affiliates aff
      ON (aff.user_id=p.a AND aff.inviter_id=p.b) OR (aff.user_id=p.b AND aff.inviter_id=p.a)
    UNION ALL
    SELECT p.a,p.b,'common_inviter',GREATEST(x.created_at,y.created_at),GREATEST(x.created_at,y.created_at)
    FROM page p JOIN user_affiliates x ON x.user_id=p.a JOIN user_affiliates y ON y.user_id=p.b
    WHERE x.inviter_id=y.inviter_id AND x.inviter_id IS NOT NULL AND x.inviter_id<>x.user_id AND y.inviter_id<>y.user_id
), page_reasons AS (
    SELECT a,b,reason,MIN(first_seen) first_seen,MAX(last_seen) last_seen FROM page_matches GROUP BY a,b,reason
), page_evidence AS (
    SELECT a,b,array_agg(reason ORDER BY reason) reasons,MIN(first_seen) first_seen,
           jsonb_agg(jsonb_build_object('reason',reason,'first_seen_at',first_seen,'last_seen_at',last_seen) ORDER BY reason) evidence
    FROM page_reasons GROUP BY a,b
), details AS (
    SELECT u.email user_email,v.email related_email,evidence.reasons,evidence.first_seen first_seen_at,p.last_seen last_seen_at,evidence.evidence,COALESCE(reviews.status,'none') status,
        COALESCE(inviter.email,'') inviter_email,
        p.high_risk,p.indicator_count,p.shared_ips,
        mine.count checkin_count,mine.reward reward_amount,theirs.count related_checkin_count,theirs.reward related_reward_amount,
        COALESCE(latest_ua.user_agent,NULLIF(u.last_login_user_agent,''),u.registration_user_agent,'') user_agent,
        COALESCE(related_ua.user_agent,NULLIF(v.last_login_user_agent,''),v.registration_user_agent,'') related_user_agent
    FROM page p JOIN page_evidence evidence USING (a,b) JOIN active_users u ON u.id=p.a JOIN active_users v ON v.id=p.b
    LEFT JOIN reviews ON reviews.a=p.a AND reviews.b=p.b
    LEFT JOIN LATERAL (
       SELECT inviter.email FROM user_affiliates aff JOIN active_users inviter ON inviter.id=aff.inviter_id
       WHERE (aff.user_id=p.a AND aff.inviter_id=p.b) OR (aff.user_id=p.b AND aff.inviter_id=p.a) ORDER BY aff.user_id LIMIT 1
    ) inviter ON true
    CROSS JOIN LATERAL (SELECT COUNT(*) count, COALESCE(SUM(reward_amount),0) reward FROM user_checkins WHERE user_id=p.a AND created_at >= $1) mine
    CROSS JOIN LATERAL (SELECT COUNT(*) count, COALESCE(SUM(reward_amount),0) reward FROM user_checkins WHERE user_id=p.b AND created_at >= $1) theirs
    LEFT JOIN LATERAL (SELECT e.user_agent FROM account_risk_events e WHERE e.user_id=p.a AND e.created_at >= $1 AND user_agent<>'' ORDER BY created_at DESC,id DESC LIMIT 1) latest_ua ON true
    LEFT JOIN LATERAL (SELECT e.user_agent FROM account_risk_events e WHERE e.user_id=p.b AND e.created_at >= $1 AND user_agent<>'' ORDER BY created_at DESC,id DESC LIMIT 1) related_ua ON true
    ORDER BY p.last_seen DESC,p.a,p.b
)
SELECT (SELECT COUNT(*) FROM filtered),COALESCE(jsonb_agg(to_jsonb(details)),'[]'::jsonb) FROM details
