package svc

import (
	"github.com/mzjianlu/tangyuan/core/logz"
	"github.com/mzjianlu/go-backstage-template/internal/config"
)

// setupLog 按配置设置日志级别、名称和保留天数。名称为空时使用服务名。
func setupLog(c config.Config) {
	cfg := c.Log
	if cfg.Prefix == "" {
		cfg.Prefix = c.Name
	}
	if err := logz.New(cfg); err != nil {
		logz.Fatal("初始化日志失败", logz.Err(err))
	}
}
