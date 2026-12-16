package svc

import (
	"context"

	"github.com/mzjianlu/go-redis/client"
	redisconf "github.com/mzjianlu/go-redis/conf"
	"github.com/mzjianlu/gokit/convert/typeconv"
)

// Cache 进程内缓存依赖，持有已连接的 Redis 客户端。
type Cache struct {
	Client *client.Cache
}

// NewCache 按配置连接 Redis。
func NewCache(c redisconf.Config) *Cache {
	return &Cache{Client: client.MustNewRedis(c)}
}

// DeleteUserToken 删除指定用户的访问令牌和刷新令牌。
func (c *Cache) DeleteUserToken(ctx context.Context, id int64) error {
	if c == nil || c.Client == nil {
		return nil
	}
	return c.Client.DeleteToken(ctx, typeconv.FormatInt64(id))
}

// Close 关闭 Redis 连接。
func (c *Cache) Close() error {
	if c == nil || c.Client == nil {
		return nil
	}
	return c.Client.Close()
}
