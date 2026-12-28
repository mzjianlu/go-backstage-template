package rolePermission

import (
	"context"
	"time"

	"github.com/mzjianlu/go-backstage-template/internal/model"
	rolePermissionModel "github.com/mzjianlu/go-backstage-template/internal/model/rolepermission"
	"github.com/mzjianlu/go-redis/client"
)

// Dao 角色-权限关联表数据访问。
type Dao struct {
	client   *model.Client
	rdb      *client.Cache
	cacheKey string
	expire   time.Duration
}

// New 创建角色-权限关联 Dao。
func New(client *model.Client, rdb *client.Cache, keyPrefix string) *Dao {
	return &Dao{
		client:   client,
		rdb:      rdb,
		cacheKey: keyPrefix + "RolePermission:",
		expire:   15 * time.Minute,
	}
}

func (d *Dao) db(tx *model.Tx) *model.Client {
	if tx != nil {
		return tx.Client()
	}
	return d.client
}

// Create 为角色写入权限关联。permissionIDs 为空时不写入。tx 为空时直接使用 client。
func (d *Dao) Create(ctx context.Context, tx *model.Tx, roleID int64, permissionIDs []int64) error {
	if len(permissionIDs) == 0 {
		return nil
	}
	c := d.db(tx)
	builders := make([]*model.RolePermissionCreate, 0, len(permissionIDs))
	for _, permissionID := range permissionIDs {
		builders = append(builders, c.RolePermission.Create().
			SetRoleID(roleID).
			SetPermissionID(permissionID))
	}
	return c.RolePermission.CreateBulk(builders...).Exec(ctx)
}

// DeleteByRoleID 按角色 ID 删除权限关联。tx 为空时直接使用 client。
func (d *Dao) DeleteByRoleID(ctx context.Context, tx *model.Tx, roleID int64) error {
	_, err := d.db(tx).RolePermission.Delete().Where(rolePermissionModel.RoleIDEQ(roleID)).Exec(ctx)
	return err
}

// DeleteByRoleIDs 按角色 ID 列表删除权限关联。tx 为空时直接使用 client。
func (d *Dao) DeleteByRoleIDs(ctx context.Context, tx *model.Tx, roleIDs []int64) error {
	if len(roleIDs) == 0 {
		return nil
	}
	_, err := d.db(tx).RolePermission.Delete().Where(rolePermissionModel.RoleIDIn(roleIDs...)).Exec(ctx)
	return err
}
