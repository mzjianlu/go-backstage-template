package instruct

import (
	"context"
	"fmt"

	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/model/migrate"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// Migrate 按 schema 新建或补齐表结构，并删除多余的列与索引。
func Migrate(ctx context.Context, client *model.Client) error {
	if client == nil {
		return nil
	}

	if err := client.Schema.Create(ctx, migrate.WithDropIndex(true), migrate.WithDropColumn(true)); err != nil {
		logz.Error("数据库结构迁移失败", logz.Err(err))
		return fmt.Errorf("数据库结构迁移失败")
	}
	logz.Info("数据库结构迁移完成")
	return nil
}
