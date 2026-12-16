package rolePermission

import (
	"time"

	"github.com/mzjianlu/go-redis/client"
	"github.com/mzjianlu/go-backstage-template/internal/model"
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
