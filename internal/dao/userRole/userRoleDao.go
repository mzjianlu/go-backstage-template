package userRole

import (
	"context"
	"time"

	"github.com/mzjianlu/go-backstage-template/internal/model"
	userRoleModel "github.com/mzjianlu/go-backstage-template/internal/model/userrole"
	"github.com/mzjianlu/go-redis/client"
)

// Dao 用户-角色关联表数据访问。
type Dao struct {
	client   *model.Client
	rdb      *client.Cache
	cacheKey string
	expire   time.Duration
}

// New 创建用户-角色关联 Dao。
func New(client *model.Client, rdb *client.Cache, keyPrefix string) *Dao {
	return &Dao{
		client:   client,
		rdb:      rdb,
		cacheKey: keyPrefix + "UserRole:",
		expire:   15 * time.Minute,
	}
}

func (d *Dao) db(tx *model.Tx) *model.Client {
	if tx != nil {
		return tx.Client()
	}
	return d.client
}

// Create 为用户写入角色关联。roleIDs 为空时不写入。tx 为空时直接使用 client。
func (d *Dao) Create(ctx context.Context, tx *model.Tx, userID int64, roleIDs []int64) error {
	if len(roleIDs) == 0 {
		return nil
	}
	c := d.db(tx)
	builders := make([]*model.UserRoleCreate, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		builders = append(builders, c.UserRole.Create().
			SetUserID(userID).
			SetRoleID(roleID))
	}
	return c.UserRole.CreateBulk(builders...).Exec(ctx)
}

// DeleteByUserID 按用户 ID 删除角色关联。tx 为空时直接使用 client。
func (d *Dao) DeleteByUserID(ctx context.Context, tx *model.Tx, userID int64) error {
	_, err := d.db(tx).UserRole.Delete().Where(userRoleModel.UserIDEQ(userID)).Exec(ctx)
	return err
}

// DeleteByUserIDs 按用户 ID 列表删除角色关联。tx 为空时直接使用 client。
func (d *Dao) DeleteByUserIDs(ctx context.Context, tx *model.Tx, userIDs []int64) error {
	if len(userIDs) == 0 {
		return nil
	}
	_, err := d.db(tx).UserRole.Delete().Where(userRoleModel.UserIDIn(userIDs...)).Exec(ctx)
	return err
}

// DeleteByRoleID 按角色 ID 删除用户关联。tx 为空时直接使用 client。
func (d *Dao) DeleteByRoleID(ctx context.Context, tx *model.Tx, roleID int64) error {
	_, err := d.db(tx).UserRole.Delete().Where(userRoleModel.RoleIDEQ(roleID)).Exec(ctx)
	return err
}

// DeleteByRoleIDs 按角色 ID 列表删除用户关联。tx 为空时直接使用 client。
func (d *Dao) DeleteByRoleIDs(ctx context.Context, tx *model.Tx, roleIDs []int64) error {
	if len(roleIDs) == 0 {
		return nil
	}
	_, err := d.db(tx).UserRole.Delete().Where(userRoleModel.RoleIDIn(roleIDs...)).Exec(ctx)
	return err
}

// FindUserIDsByRoleID 按角色 ID 查询关联用户 ID。
func (d *Dao) FindUserIDsByRoleID(ctx context.Context, roleID int64) ([]int64, error) {
	rows, err := d.client.UserRole.Query().Where(userRoleModel.RoleIDEQ(roleID)).All(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.UserID)
	}
	return ids, nil
}
