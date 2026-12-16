package file

import (
	"context"
	"time"

	"github.com/mzjianlu/go-redis/client"
	"github.com/mzjianlu/go-backstage-template/internal/model"
)

// Dao 文件表数据访问。
type Dao struct {
	client   *model.Client
	rdb      *client.Cache
	cacheKey string
	expire   time.Duration
}

// New 创建文件 Dao。
func New(client *model.Client, rdb *client.Cache, keyPrefix string) *Dao {
	return &Dao{
		client:   client,
		rdb:      rdb,
		cacheKey: keyPrefix + "File:",
		expire:   time.Hour,
	}
}

func (d *Dao) db(tx *model.Tx) *model.Client {
	if tx != nil {
		return tx.Client()
	}
	return d.client
}

// Create 写入一条上传记录。tx 为空时直接使用 client。
func (d *Dao) Create(ctx context.Context, tx *model.Tx, file *model.File) error {
	return d.db(tx).File.Create().
		SetID(file.ID).
		SetOperatorID(file.OperatorID).
		SetType(file.Type).
		SetName(file.Name).
		SetOrigName(file.OrigName).
		SetPath(file.Path).
		SetSize(file.Size).
		SetExt(file.Ext).
		Exec(ctx)
}
