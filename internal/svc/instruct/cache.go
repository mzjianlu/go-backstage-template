package instruct

import (
	"context"
	"errors"
	"fmt"

	"github.com/mzjianlu/go-backstage-template/internal/dao"
	"github.com/mzjianlu/go-redis/client"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// FlushCache 清除 SQL 缓存前缀，不影响登录令牌。缓存未连接时跳过。
func FlushCache(ctx context.Context, rdb *client.Cache) error {
	n, err := rdb.DelByPrefix(ctx, dao.CacheKeyPrefix)
	if err != nil {
		if errors.Is(err, client.ErrNotReady) {
			logz.Info("缓存未启用，跳过清除")
			return nil
		}
		logz.Error("清除缓存失败", logz.Err(err))
		return fmt.Errorf("清除缓存失败")
	}
	logz.Info("已清除缓存", logz.Int64("keys", n))
	return nil
}
