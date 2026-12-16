package userRole

import (
	"context"
	"time"

	"github.com/mzjianlu/go-redis/client"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	userRoleModel "github.com/mzjianlu/go-backstage-template/internal/model/userrole"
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
