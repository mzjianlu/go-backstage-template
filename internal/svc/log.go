package svc

import (
	"github.com/mzjianlu/go-backstage-template/internal/config"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// setupLog 按配置设置日志级别、名称和保留天数。Prefix 为空时不写前缀。
func setupLog(c config.Config) {
	if err := logz.New(c.Log); err != nil {
		logz.Fatal("初始化日志失败", logz.Err(err))
	}
}
