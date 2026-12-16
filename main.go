package main

import (
	"context"

	"github.com/mzjianlu/tangyuan/core/conf"
	"github.com/mzjianlu/tangyuan/core/logz"
	"github.com/mzjianlu/tangyuan/gs"
	"github.com/mzjianlu/go-backstage-template/internal/config"
	"github.com/mzjianlu/go-backstage-template/internal/handler"
	"github.com/mzjianlu/go-backstage-template/internal/svc"

	_ "github.com/mzjianlu/go-backstage-template/internal/model/runtime"
)

const configFile = "etc/config.yml"

func main() {
	var c config.Config
	conf.MustLoad(configFile, &c)

	server := gs.MustNewServer(c.Config)
	defer server.Stop()

	svctx := svc.NewServiceContext(c)
	ctx := context.Background()

	if err := svctx.Permission.LoadCasbinPolicies(ctx); err != nil {
		logz.Fatal("加载 Casbin 策略失败", logz.Err(err))
	}

	handler.RegisterHandlers(server, svctx)

	logz.Info("服务启动中", logz.String("host", c.Host), logz.Int("port", c.Port))
	server.Start()
}
