package svc

import (
	"context"

	"github.com/mzjianlu/gokit/snowflake"
	"github.com/mzjianlu/tangyuan/core/appoint"
	"github.com/mzjianlu/tangyuan/core/logz"
	"github.com/mzjianlu/go-backstage-template/internal/config"
	"github.com/mzjianlu/go-backstage-template/internal/dao"
)

// ServiceContext 进程内共享依赖，供 handler 使用。
type ServiceContext struct {
	Config     config.Config
	DB         *DB
	Dao        *dao.Dao
	Cache      *Cache
	Snowflake  *snowflake.Node
	Permission *Permission
}

// NewServiceContext 根据配置构造 ServiceContext，初始化日志，建立数据库与 Redis 连接，并完成迁移与种子或同步。
func NewServiceContext(c config.Config) *ServiceContext {
	setupLog(c)
	db := NewDB(c.Database)
	cache := NewCache(c.Redis)
	node := NewSnowflake(c.Node)
	if err := db.bootstrap(context.Background(), node, cache.Client); err != nil {
		logz.Fatal("初始化数据失败", logz.Err(err))
	}
	s := &ServiceContext{
		Config:     c,
		DB:         db,
		Dao:        dao.New(db.Client, cache.Client),
		Cache:      cache,
		Snowflake:  node,
		Permission: NewPermission(db.Client),
	}
	appoint.AddFinishListener(s.close)
	return s
}

// close 在 HTTP 关闭后释放 Redis 与数据库。
func (s *ServiceContext) close() {
	if s.Cache != nil {
		if err := s.Cache.Close(); err != nil {
			logz.Error("关闭 Redis 失败", logz.Err(err))
		}
	}
	if s.DB != nil {
		if err := s.DB.Close(); err != nil {
			logz.Error("关闭数据库失败", logz.Err(err))
		}
	}
}
