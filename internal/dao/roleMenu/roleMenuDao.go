package roleMenu

import (
	"time"

	"github.com/mzjianlu/go-redis/client"
	"github.com/mzjianlu/go-backstage-template/internal/model"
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
