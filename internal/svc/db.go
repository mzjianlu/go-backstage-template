package svc

import (
	"context"

	"entgo.io/ent/dialect"
	"github.com/mzjianlu/go-databasts/conf/postgres"
	"github.com/mzjianlu/go-databasts/ent_database"
	"github.com/mzjianlu/go-redis/client"
	"github.com/mzjianlu/gokit/snowflake"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc/instruct"
)

// DB 进程内数据库依赖，持有 ent 驱动并创建客户端。
type DB struct {
	Driver dialect.Driver
	Client *model.Client
}

// NewDB 按配置连接数据库，并创建唯一 ent Client（不自动迁移）。
func NewDB(c postgres.Config) *DB {
	drv := ent_database.MustNewDatastore(c)
	return &DB{
		Driver: drv,
		Client: model.NewClient(model.Driver(drv)),
	}
}

// Close 关闭数据库连接。
func (db *DB) Close() error {
	if db == nil || db.Driver == nil {
		return nil
	}
	return db.Driver.Close()
}

// bootstrap 迁移表结构。没有创始人时灌入种子；种子已存在则先清空再灌入。已有创始人时同步并清除 SQL 缓存。不创建用户。
func (db *DB) bootstrap(ctx context.Context, node *snowflake.Node, rdb *client.Cache) error {
	if err := instruct.Migrate(ctx, db.Client); err != nil {
		return err
	}

	founder, err := instruct.HasFounder(ctx, db.Client)
	if err != nil {
		return err
	}
	if founder {
		if err = instruct.Update(ctx, db.Client, node); err != nil {
			return err
		}
		return instruct.FlushCache(ctx, rdb)
	}

	empty, err := instruct.CatalogEmpty(ctx, db.Client)
	if err != nil {
		return err
	}
	if !empty {
		if err = instruct.Clear(ctx, db.Client); err != nil {
			return err
		}
		if err = instruct.FlushCache(ctx, rdb); err != nil {
			return err
		}
	}
	return instruct.Seed(ctx, db.Client, node)
}
