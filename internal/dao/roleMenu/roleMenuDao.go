package roleMenu

import (
	"context"
	"time"

	"github.com/mzjianlu/go-backstage-template/internal/model"
	roleMenuModel "github.com/mzjianlu/go-backstage-template/internal/model/rolemenu"
	"github.com/mzjianlu/go-redis/client"
)

// Dao 角色-菜单关联表数据访问。
type Dao struct {
	client   *model.Client
	rdb      *client.Cache
	cacheKey string
	expire   time.Duration
}

// New 创建角色-菜单关联 Dao。
func New(client *model.Client, rdb *client.Cache, keyPrefix string) *Dao {
	return &Dao{
		client:   client,
		rdb:      rdb,
		cacheKey: keyPrefix + "RoleMenu:",
		expire:   30 * time.Minute,
	}
}

func (d *Dao) db(tx *model.Tx) *model.Client {
	if tx != nil {
		return tx.Client()
	}
	return d.client
}

// Create 为角色写入菜单关联。menuIDs 为空时不写入。tx 为空时直接使用 client。
func (d *Dao) Create(ctx context.Context, tx *model.Tx, roleID int64, menuIDs []int64) error {
	if len(menuIDs) == 0 {
		return nil
	}
	c := d.db(tx)
	builders := make([]*model.RoleMenuCreate, 0, len(menuIDs))
	for _, menuID := range menuIDs {
		builders = append(builders, c.RoleMenu.Create().
			SetRoleID(roleID).
			SetMenuID(menuID))
	}
	return c.RoleMenu.CreateBulk(builders...).Exec(ctx)
}

// DeleteByRoleID 按角色 ID 删除菜单关联。tx 为空时直接使用 client。
func (d *Dao) DeleteByRoleID(ctx context.Context, tx *model.Tx, roleID int64) error {
	_, err := d.db(tx).RoleMenu.Delete().Where(roleMenuModel.RoleIDEQ(roleID)).Exec(ctx)
	return err
}

// DeleteByRoleIDs 按角色 ID 列表删除菜单关联。tx 为空时直接使用 client。
func (d *Dao) DeleteByRoleIDs(ctx context.Context, tx *model.Tx, roleIDs []int64) error {
	if len(roleIDs) == 0 {
		return nil
	}
	_, err := d.db(tx).RoleMenu.Delete().Where(roleMenuModel.RoleIDIn(roleIDs...)).Exec(ctx)
	return err
}
