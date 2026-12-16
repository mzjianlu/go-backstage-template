package model

import (
	"context"

	"entgo.io/ent/dialect/sql"
)

// Dialect 返回当前客户端使用的 SQL 方言。
func (c *Client) Dialect() string {
	if c == nil || c.driver == nil {
		return ""
	}
	return c.driver.Dialect()
}

// QueryRows 用当前客户端的连接执行查询并写入 rows。
func (c *Client) QueryRows(ctx context.Context, query string, args any, rows *sql.Rows) error {
	return c.driver.Query(ctx, query, args, rows)
}
