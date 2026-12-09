package repository

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

type userSupportRepository struct{ db *sql.DB }

func NewUserSupportRepository(sqlDB *sql.DB) service.UserSupportRepository {
	return &userSupportRepository{db: sqlDB}
}

const supportAccessSQL = `SELECT EXISTS (
	SELECT 1 FROM users u LEFT JOIN user_support_access a ON a.user_id=u.id
	WHERE u.id=$1 AND u.deleted_at IS NULL AND u.status='active'
	AND (u.role='admin' OR (u.role='sub_admin' AND COALESCE(a.enabled,FALSE)))
)`
const supportMainAdminSQL = `SELECT EXISTS (SELECT 1 FROM users WHERE id=$1 AND deleted_at IS NULL AND status='active' AND role='admin')`

func (r *userSupportRepository) CanAccess(ctx context.Context, actorID int64) (bool, error) {
	var allowed bool
	err := r.db.QueryRowContext(ctx, supportAccessSQL, actorID).Scan(&allowed)
	return allowed, err
}

func (r *userSupportRepository) Search(ctx context.Context, actorID int64, query string) ([]service.UserSupportSuggestion, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := r.checkReadAccess(ctx, actorID); err != nil {
		return nil, err
	}
	query = strings.TrimSpace(query)
	if query == "" || len(query) > 254 || strings.ContainsAny(query, "\r\n\x00") {
		return nil, service.ErrUserSupportInvalidAccount
	}
	escaped := escapeLikeWildcards(strings.ToLower(query))
	rows, err := r.db.QueryContext(ctx, `SELECT u.id,u.email FROM users u WHERE u.deleted_at IS NULL AND u.status='active'
	AND (LOWER(TRIM(u.email)) LIKE $1 ESCAPE '\' OR u.id::text LIKE $2 ESCAPE '\')
	ORDER BY (u.id::text LIKE $2 ESCAPE '\') DESC,u.id ASC LIMIT 8`, "%"+escaped+"%", escaped+"%")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := make([]service.UserSupportSuggestion, 0, 8)
	for rows.Next() {
		var item service.UserSupportSuggestion
		if err = rows.Scan(&item.ID, &item.Email); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if err = r.checkReadAccess(ctx, actorID); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *userSupportRepository) Lookup(ctx context.Context, actorID int64, account string) (*service.UserSupportGrantResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := r.checkReadAccess(ctx, actorID); err != nil {
		return nil, err
	}
	account = strings.TrimSpace(account)
	if account == "" || len(account) > 254 || strings.ContainsAny(account, "\r\n\x00") {
		return nil, service.ErrUserSupportInvalidAccount
	}
	result := &service.UserSupportGrantResult{Trial: service.UserSupportTrial{Status: "eligible", Amount: service.UserSupportTrialAmount}}
	var err error
	if id, parseErr := strconv.ParseInt(account, 10, 64); parseErr == nil && id > 0 {
		err = r.db.QueryRowContext(ctx, `SELECT id,email,balance FROM users WHERE id=$1 AND deleted_at IS NULL AND status='active'`, id).
			Scan(&result.User.ID, &result.User.Email, &result.User.Balance)
	} else {
		var id int64
		id, err = supportUniqueEmailID(ctx, r.db, account)
		if err != nil {
			return nil, err
		}
		// Revalidate the exact identity after disambiguation, without taking a
		// wallet/advisory lock or changing eligibility during a support read.
		err = r.db.QueryRowContext(ctx, `SELECT id,email,balance FROM users WHERE id=$1 AND LOWER(TRIM(email))=$2 AND deleted_at IS NULL AND status='active'`, id, normalizeEmailLookupValue(account)).
			Scan(&result.User.ID, &result.User.Email, &result.User.Balance)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrUserSupportUserNotFound
	}
	if err != nil {
		return nil, err
	}
	err = r.db.QueryRowContext(ctx, `SELECT amount::integer,granted_at,legacy FROM support_trial_grants WHERE user_id=$1`, result.User.ID).
		Scan(&result.Trial.Amount, &result.Trial.GrantedAt, &result.Trial.Legacy)
	if err == nil {
		result.Trial.Status = "already_received"
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	} else {
		var ledgerID int64
		err = r.db.QueryRowContext(ctx, `SELECT id,COALESCE(used_at,created_at) FROM redeem_codes
		WHERE used_by=$1 AND type='admin_balance' AND status='used' AND value=15 ORDER BY id ASC LIMIT 1`, result.User.ID).
			Scan(&ledgerID, &result.Trial.GrantedAt)
		if err == nil {
			result.Trial.Status, result.Trial.Legacy = "already_received", true
		} else if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}
	if err = r.checkReadAccess(ctx, actorID); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *userSupportRepository) checkReadAccess(ctx context.Context, actorID int64) error {
	if actorID <= 0 {
		return service.ErrUserSupportForbidden
	}
	allowed, err := r.CanAccess(ctx, actorID)
	if err != nil {
		return err
	}
	if !allowed {
		return service.ErrUserSupportForbidden
	}
	return nil
}

func (r *userSupportRepository) GetAccess(ctx context.Context, actorID, targetID int64) (bool, error) {
	var main bool
	if err := r.db.QueryRowContext(ctx, supportMainAdminSQL, actorID).Scan(&main); err != nil {
		return false, err
	}
	if !main {
		return false, service.ErrUserSupportForbidden
	}
	var enabled bool
	err := r.db.QueryRowContext(ctx, `SELECT CASE WHEN u.role='admin' AND u.status='active' THEN TRUE ELSE COALESCE(a.enabled,FALSE) END FROM users u
	LEFT JOIN user_support_access a ON a.user_id=u.id WHERE u.id=$1 AND u.deleted_at IS NULL AND u.role IN ('sub_admin','admin')`, targetID).Scan(&enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return false, service.ErrUserSupportUserNotFound
	}
	return enabled, err
}

func (r *userSupportRepository) SetAccess(ctx context.Context, actorID, targetID int64, enabled bool) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var main bool
	if err = tx.QueryRowContext(ctx, supportMainAdminSQL, actorID).Scan(&main); err != nil {
		return err
	}
	if !main {
		return service.ErrUserSupportForbidden
	}
	var role, status string
	err = tx.QueryRowContext(ctx, `SELECT role,status FROM users WHERE id=$1 AND deleted_at IS NULL FOR UPDATE`, targetID).Scan(&role, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return service.ErrUserSupportUserNotFound
	}
	if err != nil {
		return err
	}
	if role == service.RoleAdmin {
		return service.ErrUserSupportForbidden
	}
	if role != service.RoleSubAdmin || (enabled && status != service.StatusActive) {
		return service.ErrUserSupportUserNotFound
	}
	if err = tx.QueryRowContext(ctx, supportMainAdminSQL, actorID).Scan(&main); err != nil {
		return err
	}
	if !main {
		return service.ErrUserSupportForbidden
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO user_support_access(user_id,enabled,updated_by) VALUES($1,$2,$3)
	ON CONFLICT(user_id) DO UPDATE SET enabled=EXCLUDED.enabled,updated_by=EXCLUDED.updated_by,updated_at=NOW()`, targetID, enabled, actorID)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *userSupportRepository) LookupAndGrant(ctx context.Context, actorID int64, account string) (*service.UserSupportGrantResult, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	var allowed bool
	if err = tx.QueryRowContext(ctx, supportAccessSQL, actorID).Scan(&allowed); err != nil {
		return nil, err
	}
	if !allowed {
		return nil, service.ErrUserSupportForbidden
	}
	account = strings.TrimSpace(account)
	result := &service.UserSupportGrantResult{Trial: service.UserSupportTrial{Status: "already_received", Amount: service.UserSupportTrialAmount}}
	// Resolve identity first. Shared trial risk locks must precede wallet locks.
	if id, parseErr := strconv.ParseInt(account, 10, 64); parseErr == nil && id > 0 {
		err = tx.QueryRowContext(ctx, `SELECT id,email,balance FROM users WHERE id=$1 AND deleted_at IS NULL AND status='active'`, id).Scan(&result.User.ID, &result.User.Email, &result.User.Balance)
	} else {
		// Share the registration/profile-update normalized-email lock so no
		// matching identity can be inserted or renamed between disambiguation
		// and the wallet lock. Legacy spacing/case collisions must never pick
		// whichever row QueryRow happens to return and credit the wrong user.
		if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, advisoryLockHash(normalizedEmailUniquenessLockKey(account))); err != nil {
			return nil, err
		}
		var id int64
		id, err = supportUniqueEmailID(ctx, tx, account)
		if err != nil {
			return nil, err
		}
		err = tx.QueryRowContext(ctx, `SELECT id,email,balance FROM users WHERE id=$1 AND LOWER(TRIM(email))=$2 AND deleted_at IS NULL AND status='active'`, id, normalizeEmailLookupValue(account)).Scan(&result.User.ID, &result.User.Email, &result.User.Balance)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrUserSupportUserNotFound
	}
	if err != nil {
		return nil, err
	}
	claim, err := service.ClaimSupportTrialForOperator(ctx, tx, result.User.ID, actorID)
	if err != nil {
		return nil, err
	}
	// Check again after waiting for trial locks. A revoked caller must not be
	// allowed to credit based on a stale service-layer or pre-lock decision.
	if err = tx.QueryRowContext(ctx, supportAccessSQL, actorID).Scan(&allowed); err != nil {
		return nil, err
	}
	if !allowed {
		return nil, service.ErrUserSupportForbidden
	}
	if err = tx.QueryRowContext(ctx, `SELECT id,email,balance FROM users WHERE id=$1 AND deleted_at IS NULL AND status='active'`, result.User.ID).Scan(&result.User.ID, &result.User.Email, &result.User.Balance); err != nil {
		return nil, err
	}
	if !strings.Contains(account, "@") || normalizeEmailLookupValue(result.User.Email) == normalizeEmailLookupValue(account) {
		result.Trial.Amount = claim.Application.Amount
		result.Trial.Legacy = claim.Application.Legacy
		if claim.Application.GrantedAt != nil {
			result.Trial.GrantedAt = *claim.Application.GrantedAt
		}
	} else {
		return nil, service.ErrUserSupportUserNotFound
	}
	if claim.GrantedNow {
		result.Trial.Status = "granted"
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	if err := service.TrialClaimStatusError(claim.Application.Status); err != nil {
		return nil, err
	}
	return result, nil
}

type supportRowsQueryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func supportUniqueEmailID(ctx context.Context, queryer supportRowsQueryer, account string) (int64, error) {
	rows, err := queryer.QueryContext(ctx, `SELECT id FROM users WHERE LOWER(TRIM(email))=$1 AND deleted_at IS NULL ORDER BY id LIMIT 2`, normalizeEmailLookupValue(account))
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()
	var id int64
	count := 0
	for rows.Next() {
		if err = rows.Scan(&id); err != nil {
			return 0, err
		}
		count++
	}
	if err = rows.Err(); err != nil {
		return 0, err
	}
	if count == 0 {
		return 0, service.ErrUserSupportUserNotFound
	}
	if count > 1 {
		return 0, service.ErrUserSupportInvalidAccount
	}
	return id, nil
}

// Match the Unicode whitespace removed by strings.TrimSpace when the model is
// projected. This keeps older padded identifiers selectable by their display name.
const supportModelTrimCharsSQL = `E'\t\n\u000B\f\r \u0085\u00A0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200A\u2028\u2029\u202F\u205F\u3000'`

func supportRequestedModelSQL(column string) string {
	return "BTRIM(" + column + ", " + supportModelTrimCharsSQL + ")"
}

func supportErrorHistoryWhere(userID int64) (string, []any) {
	return buildOpsErrorLogsWhere(&service.OpsErrorLogFilter{
		UserID: &userID, View: "all", ExcludeCountTokens: true, ExcludeCanceledRequests: true,
	})
}

func (r *userSupportRepository) ListModelContexts(ctx context.Context, userID int64, model string) ([]service.UserSupportModelContext, error) {
	if userID <= 0 {
		return nil, service.ErrUserSupportUserNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	errorWhere, args := supportErrorHistoryWhere(userID)
	args = append(args, userID)
	usageWhere := "WHERE user_id=$" + itoa(len(args))
	if model == "" {
		// Only the dropdown is time-limited. The selected model's records
		// and group visibility evidence may predate this window.
		const recent = " BETWEEN CURRENT_TIMESTAMP - INTERVAL '168 hours' AND CURRENT_TIMESTAMP"
		usageWhere += " AND created_at" + recent
		errorWhere += " AND e.created_at" + recent
	}
	query := `SELECT DISTINCT ` + supportRequestedModelSQL("requested_model") + ` AS name, COALESCE(group_id,0)
		FROM (SELECT requested_model, group_id FROM usage_logs ` + usageWhere + `
		      UNION ALL SELECT e.requested_model, e.group_id FROM ops_error_logs e ` + errorWhere + `) history
		WHERE ` + supportRequestedModelSQL("requested_model")
	if model == "" {
		query += " <> ''"
	} else {
		args = append(args, model)
		query += " = $" + itoa(len(args))
	}
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var result []service.UserSupportModelContext
	for rows.Next() {
		var item service.UserSupportModelContext
		if err := rows.Scan(&item.RequestedModel, &item.GroupID); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func supportRecordModelPredicate(alias string, args []any, filters []service.UserSupportModelFilter) (string, []any) {
	if len(filters) == 0 || filters[0].Model == "" {
		return "", args
	}
	f := filters[0]
	args = append(args, f.Model)
	predicate := " AND " + supportRequestedModelSQL(alias+".requested_model") + " = $" + itoa(len(args))
	if f.GroupIDs != nil {
		args = append(args, pq.Array(f.GroupIDs))
		predicate += " AND " + alias + ".group_id = ANY($" + itoa(len(args)) + "::bigint[])"
	}
	return predicate, args
}

func (r *userSupportRepository) ListUsage(ctx context.Context, userID int64, filters ...service.UserSupportModelFilter) ([]service.UserSupportUsageRecord, error) {
	if userID <= 0 {
		return nil, service.ErrUserSupportUserNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	modelWhere, args := supportRecordModelPredicate("usage_logs", []any{userID, service.RequestTypeSync, service.RequestTypeStream, service.RequestTypeWSV2, service.RequestTypeCyberBlocked}, filters)
	rows, err := r.db.QueryContext(ctx, `SELECT ul.id,ul.created_at,COALESCE(ul.requested_model,''),COALESCE(ul.group_id,0),COALESCE(g.name,''),
	CASE WHEN o.input_tokens_source='unreported' THEN NULL ELSE ul.input_tokens END,
	CASE WHEN o.output_tokens_source='unreported' THEN NULL ELSE ul.output_tokens END,
	ul.cache_creation_tokens,ul.cache_read_tokens,GREATEST(ul.actual_cost-ul.compensated_cost,0),ul.duration_ms,ul.first_token_ms,
	CASE WHEN o.output_tokens_source IS DISTINCT FROM 'unreported'
	AND ul.output_tokens>0 AND ul.duration_ms>0 AND ul.image_count=0 AND ul.image_output_tokens=0
	AND COALESCE(ul.billing_mode,'')<>'image' AND ul.request_type IN ($2,$3,$4,$5)
	THEN ul.output_tokens*1000.0/NULLIF(ul.duration_ms,0) ELSE NULL END,ul.stream,
	COALESCE(o.collector_version,0),COALESCE(o.http_status,0),COALESCE(o.upstream_status,0),
	COALESCE(o.has_text,FALSE),COALESCE(o.has_tool_call,FALSE),COALESCE(o.has_reasoning,FALSE),COALESCE(o.has_media,FALSE),
	COALESCE(o.stream_completed,FALSE),COALESCE(o.disconnect_source,''),COALESCE(o.upstream_error_kind,'')
	FROM (SELECT id,created_at,requested_model,group_id,input_tokens,output_tokens,cache_creation_tokens,cache_read_tokens,
	actual_cost,compensated_cost,duration_ms,first_token_ms,stream,image_count,image_output_tokens,billing_mode,request_type
	FROM usage_logs WHERE user_id=$1`+modelWhere+` ORDER BY created_at DESC,id DESC LIMIT 10) ul
	LEFT JOIN groups g ON g.id=ul.group_id
	LEFT JOIN LATERAL (SELECT collector_version,http_status,upstream_status,has_text,has_tool_call,has_reasoning,has_media,
	stream_completed,disconnect_source,upstream_error_kind,input_tokens_source,output_tokens_source FROM usage_response_outcomes
	WHERE usage_log_id=ul.id AND user_id=$1 ORDER BY id DESC LIMIT 1) o ON TRUE ORDER BY ul.created_at DESC,ul.id DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := make([]service.UserSupportUsageRecord, 0, 10)
	for rows.Next() {
		item := service.UserSupportUsageRecord{ModelContext: &service.UserSupportModelContext{}}
		var input, output, cacheCreation, cache, duration, first sql.NullInt64
		var outputTPS sql.NullFloat64
		var outcome service.ResponseOutcome
		if err = rows.Scan(&item.ID, &item.CreatedAt, &item.Model, &item.ModelContext.GroupID, &item.GroupName, &input, &output, &cacheCreation, &cache, &item.ChargedAmount, &duration, &first, &outputTPS, &item.Stream,
			&outcome.CollectorVersion, &outcome.HTTPStatus, &outcome.UpstreamStatus, &outcome.HasText, &outcome.HasToolCall, &outcome.HasReasoning, &outcome.HasMedia,
			&outcome.StreamCompleted, &outcome.DisconnectSource, &outcome.UpstreamErrorKind); err != nil {
			return nil, err
		}
		item.InputTokens = supportInt64Pointer(input)
		item.OutputTokens = supportInt64Pointer(output)
		item.CacheCreationTokens = supportInt64Pointer(cacheCreation)
		item.CacheReadTokens = supportInt64Pointer(cache)
		item.DurationMs = supportInt64Pointer(duration)
		item.FirstTokenMs = supportInt64Pointer(first)
		if outputTPS.Valid {
			item.OutputTPS = &outputTPS.Float64
		}
		item.ModelContext.RequestedModel = strings.TrimSpace(item.Model)
		item.Model = service.PublicUserSupportModel(item.Model)
		item.GroupName = service.PublicUserSupportGroupName(item.GroupName)
		item.Status = string(service.ClassifyUsageRequestStatus(&outcome))
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *userSupportRepository) ListErrors(ctx context.Context, userID int64, filters ...service.UserSupportModelFilter) ([]service.UserSupportErrorRecord, error) {
	if userID <= 0 {
		return nil, service.ErrUserSupportUserNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	// Reuse only the user-visible request filter, never the broad Ops DTO or
	// its provider-preferred status/message/model projection.
	where, args := supportErrorHistoryWhere(userID)
	modelWhere, args := supportRecordModelPredicate("e", args, filters)
	rows, err := r.db.QueryContext(ctx, `SELECT e.id,e.created_at,COALESCE(e.requested_model,''),COALESCE(e.group_id,0),COALESCE(g.name,''),
	CASE WHEN e.status_code BETWEEN 100 AND 599 THEN e.status_code ELSE NULL END,e.error_phase,e.error_type,
	COALESCE(e.error_message,''),COALESCE(e.upstream_error_message,'')
	FROM ops_error_logs e LEFT JOIN groups g ON g.id=e.group_id `+where+modelWhere+` ORDER BY e.created_at DESC,e.id DESC LIMIT 10`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := make([]service.UserSupportErrorRecord, 0, 10)
	for rows.Next() {
		item := service.UserSupportErrorRecord{ModelContext: &service.UserSupportModelContext{}}
		var status sql.NullInt64
		var phase, kind, primaryMessage, upstreamMessage string
		if err = rows.Scan(&item.ID, &item.CreatedAt, &item.Model, &item.ModelContext.GroupID, &item.GroupName, &status, &phase, &kind, &primaryMessage, &upstreamMessage); err != nil {
			return nil, err
		}
		item.ModelContext.RequestedModel = strings.TrimSpace(item.Model)
		item.Model = service.PublicUserSupportModel(item.Model)
		item.GroupName = service.PublicUserSupportGroupName(item.GroupName)
		item.StatusCode = supportInt64Pointer(status)
		item.ErrorKind = service.PublicUserSupportErrorKind(phase)
		item.Category = service.UserSupportErrorCategory(phase, kind)
		item.OriginalMessage = service.PublicUserSupportOriginalMessage(primaryMessage, upstreamMessage)
		result = append(result, item)
	}
	return result, rows.Err()
}

func supportInt64Pointer(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	x := value.Int64
	return &x
}
