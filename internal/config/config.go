package config

import (
	"github.com/mzjianlu/go-databasts/conf/postgres"
	redisconf "github.com/mzjianlu/go-redis/conf"
	"github.com/mzjianlu/tangyuan/gs"
)

// Config 服务配置，嵌入汤圆 HTTP 配置，并带上 Postgres 与 Redis。
type Config struct {
	gs.Config `mapstructure:",squash"`
	Database  postgres.Config  `mapstructure:"database"`
	Redis     redisconf.Config `mapstructure:"redis"`
}
