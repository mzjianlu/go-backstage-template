package permission

import (
	"context"
	"time"

	"github.com/mzjianlu/go-redis/client"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	permissionModel "github.com/mzjianlu/go-backstage-template/internal/model/permission"
)

// Dao 权限表数据访问。
type Dao struct {
	client   *model.Client
	rdb      *client.Cache
	cacheKey string
	expire   time.Duration
}

// New 创建权限 Dao。
func New(client *model.Client, rdb *client.Cache, keyPrefix string) *Dao {
	return &Dao{
		client:   client,
		rdb:      rdb,
		cacheKey: keyPrefix + "Permission:",
		expire:   30 * time.Minute,
	}
}

// FindByCodes 按权限编码批量查询。
func (d *Dao) FindByCodes(ctx context.Context, codes []string) ([]*model.Permission, error) {
	if len(codes) == 0 {
		return []*model.Permission{}, nil
	}
	return d.client.Permission.Query().Where(permissionModel.CodeIn(codes...)).All(ctx)
}
