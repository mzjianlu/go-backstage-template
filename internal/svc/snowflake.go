package svc

import (
	"github.com/mzjianlu/gokit/snowflake"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// NewSnowflake 按节点号创建雪花节点。节点号范围 0–1023。
func NewSnowflake(nodeID int64) *snowflake.Node {
	node, err := snowflake.NewNode(nodeID)
	if err != nil {
		logz.Fatal("初始化雪花节点失败", logz.Err(err), logz.Int64("node", nodeID))
	}
	return node
}
