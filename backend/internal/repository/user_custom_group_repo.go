package repository

import (
	"context"
	"database/sql"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/apikey"
	"github.com/Wei-Shaw/sub2api/ent/usercustomgroup"
	"github.com/Wei-Shaw/sub2api/ent/usercustomgroupmodel"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type userCustomGroupRepository struct {
	client *dbent.Client
	db     *sql.DB
}

const userCustomGroupModelInsertBatchSize = 500

func NewUserCustomGroupRepository(client *dbent.Client, db *sql.DB) service.UserCustomGroupRepository {
	return &userCustomGroupRepository{client: client, db: db}
}

func (r *userCustomGroupRepository) ListByUserID(ctx context.Context, userID int64) ([]service.UserCustomGroup, error) {
	rows, err := r.client.UserCustomGroup.Query().Where(usercustomgroup.UserIDEQ(userID), usercustomgroup.DeletedAtIsNil()).WithModels(func(q *dbent.UserCustomGroupModelQuery) { q.WithSourceGroup() }).Order(dbent.Desc(usercustomgroup.FieldCreatedAt)).All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]service.UserCustomGroup, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapUserCustomGroup(row))
	}
	return out, nil
}

func (r *userCustomGroupRepository) GetOwned(ctx context.Context, id, userID int64) (*service.UserCustomGroup, error) {
	row, err := r.client.UserCustomGroup.Query().Where(usercustomgroup.IDEQ(id), usercustomgroup.UserIDEQ(userID), usercustomgroup.DeletedAtIsNil()).WithModels(func(q *dbent.UserCustomGroupModelQuery) { q.WithSourceGroup() }).Only(ctx)
	if dbent.IsNotFound(err) {
		return nil, service.ErrUserCustomGroupNotFound
	}
	if err != nil {
		return nil, err
	}
	out := mapUserCustomGroup(row)
	return &out, nil
}

func (r *userCustomGroupRepository) Create(ctx context.Context, group *service.UserCustomGroup, models []service.UserCustomGroupModelInput) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockCustomGroupModelSources(ctx, tx.Client(), models); err != nil {
		return err
	}
	row, err := tx.UserCustomGroup.Create().SetUserID(group.UserID).SetName(group.Name).SetStatus(group.Status).Save(ctx)
	if err != nil {
		return err
	}
	if err = createCustomGroupModels(ctx, tx.Client(), row.ID, models); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	group.ID, group.CreatedAt, group.UpdatedAt = row.ID, row.CreatedAt, row.UpdatedAt
	return nil
}

func (r *userCustomGroupRepository) Update(ctx context.Context, group *service.UserCustomGroup, models *[]service.UserCustomGroupModelInput) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if models != nil {
		// Take source locks before the custom-group row lock. The deleter locks
		// the source before deleting model rows, so reversing this order can
		// deadlock a model replacement against source-group deletion.
		if err := lockCustomGroupModelSources(ctx, tx.Client(), *models); err != nil {
			return err
		}
	}
	n, err := tx.UserCustomGroup.Update().Where(usercustomgroup.IDEQ(group.ID), usercustomgroup.UserIDEQ(group.UserID), usercustomgroup.DeletedAtIsNil()).SetName(group.Name).SetStatus(group.Status).Save(ctx)
	if err != nil {
		return err
	}
	if n == 0 {
		return service.ErrUserCustomGroupNotFound
	}
	if models != nil {
		remove := tx.UserCustomGroupModel.Delete().Where(usercustomgroupmodel.CustomGroupIDEQ(group.ID))
		if len(group.SuspendedModelIDs) > 0 {
			remove = remove.Where(usercustomgroupmodel.IDNotIn(group.SuspendedModelIDs...))
		}
		if _, err = remove.Exec(ctx); err != nil {
			return err
		}
		if err = createCustomGroupModels(ctx, tx.Client(), group.ID, *models); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func createCustomGroupModels(ctx context.Context, client *dbent.Client, customGroupID int64, models []service.UserCustomGroupModelInput) error {
	for start := 0; start < len(models); start += userCustomGroupModelInsertBatchSize {
		end := min(start+userCustomGroupModelInsertBatchSize, len(models))
		builders := make([]*dbent.UserCustomGroupModelCreate, 0, end-start)
		for _, model := range models[start:end] {
			builders = append(builders, client.UserCustomGroupModel.Create().
				SetCustomGroupID(customGroupID).
				SetPublicModel(model.PublicModel).
				SetSourceGroupID(model.SourceGroupID).
				SetSourceModel(model.SourceModel),
			)
		}
		if err := client.UserCustomGroupModel.CreateBulk(builders...).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

func lockCustomGroupModelSources(ctx context.Context, exec sqlExecutor, models []service.UserCustomGroupModelInput) error {
	groupIDs := make([]int64, 0, len(models))
	for _, model := range models {
		groupIDs = append(groupIDs, model.SourceGroupID)
	}
	// lockLiveGroups locks matching rows in ascending ID order and rechecks
	// deleted_at after any wait, including when validation preceded deletion.
	return lockLiveGroups(ctx, exec, groupIDs)
}

func (r *userCustomGroupRepository) Delete(ctx context.Context, id, userID int64) error {
	n, err := r.client.UserCustomGroup.Update().Where(usercustomgroup.IDEQ(id), usercustomgroup.UserIDEQ(userID), usercustomgroup.DeletedAtIsNil()).SetDeletedAt(time.Now()).SetStatus(service.StatusDisabled).Save(ctx)
	if err != nil {
		return err
	}
	if n == 0 {
		return service.ErrUserCustomGroupNotFound
	}
	return nil
}

func (r *userCustomGroupRepository) DeleteAndUnbindAPIKeys(ctx context.Context, id, userID int64) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var lockedID int64
	if err := tx.QueryRowContext(ctx, `
		SELECT id
		FROM user_custom_groups
		WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
		FOR UPDATE
	`, id, userID).Scan(&lockedID); err != nil {
		if err == sql.ErrNoRows {
			return 0, service.ErrUserCustomGroupNotFound
		}
		return 0, err
	}
	if lockedID != id {
		return 0, service.ErrUserCustomGroupNotFound
	}

	result, err := tx.ExecContext(ctx, `
		UPDATE api_keys
		SET custom_group_id = NULL, updated_at = NOW()
		WHERE custom_group_id = $1 AND deleted_at IS NULL
	`, id)
	if err != nil {
		return 0, err
	}
	unboundCount64, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	result, err = tx.ExecContext(ctx, `
		UPDATE user_custom_groups
		SET deleted_at = NOW(), status = $3, updated_at = NOW()
		WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
	`, id, userID, service.StatusDisabled)
	if err != nil {
		return 0, err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if updated != 1 {
		return 0, service.ErrUserCustomGroupNotFound
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return int(unboundCount64), nil
}

func (r *userCustomGroupRepository) CountByUserID(ctx context.Context, userID int64) (int, error) {
	return r.client.UserCustomGroup.Query().Where(usercustomgroup.UserIDEQ(userID), usercustomgroup.DeletedAtIsNil()).Count(ctx)
}
func (r *userCustomGroupRepository) CountBoundAPIKeys(ctx context.Context, id int64) (int, error) {
	return r.client.APIKey.Query().Where(apikey.CustomGroupIDEQ(id), apikey.DeletedAtIsNil()).Count(ctx)
}

func (r *userCustomGroupRepository) ResolveModel(ctx context.Context, id, userID int64, model string) (*service.UserCustomGroupModel, error) {
	row, err := r.client.UserCustomGroupModel.Query().Where(usercustomgroupmodel.CustomGroupIDEQ(id), usercustomgroupmodel.PublicModelEqualFold(model), usercustomgroupmodel.HasCustomGroupWith(usercustomgroup.UserIDEQ(userID), usercustomgroup.DeletedAtIsNil(), usercustomgroup.StatusEQ(service.StatusActive))).WithSourceGroup().Only(ctx)
	if dbent.IsNotFound(err) {
		return nil, service.ErrUserCustomGroupInvalidModel
	}
	if err != nil {
		return nil, err
	}
	out := mapUserCustomGroupModel(row)
	return &out, nil
}

func mapUserCustomGroup(row *dbent.UserCustomGroup) service.UserCustomGroup {
	out := service.UserCustomGroup{ID: row.ID, UserID: row.UserID, Name: row.Name, Status: row.Status, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, Models: []service.UserCustomGroupModel{}}
	for _, m := range row.Edges.Models {
		out.Models = append(out.Models, mapUserCustomGroupModel(m))
	}
	return out
}

func mapUserCustomGroupModel(row *dbent.UserCustomGroupModel) service.UserCustomGroupModel {
	out := service.UserCustomGroupModel{ID: row.ID, CustomGroupID: row.CustomGroupID, PublicModel: row.PublicModel, SourceGroupID: row.SourceGroupID, SourceModel: row.SourceModel, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
	if row.Edges.SourceGroup != nil {
		out.SourceGroup = groupEntityToService(row.Edges.SourceGroup)
	}
	return out
}
