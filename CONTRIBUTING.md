# 贡献说明

改代码前先读 [AGENTS.md](AGENTS.md) 和 [docs/standards/README.md](docs/standards/README.md)。

## 改哪里

| 想改什么 | 先看 |
|----------|------|
| 新接口 | `internal/handler/routes.go`，再按领域加 Handler 和 Logic |
| 业务规则 | 同领域已有的 `internal/logic` |
| 表结构 | `schema/model`，然后 `go generate ./schema/...` |
| 权限和菜单种子 | `etc/casbin/` |
| 配置字段 | `internal/config` 与 `etc/config.yml` |

一个请求一个 Handler 文件、一个 Logic 文件。不要手改 `internal/model`。

## 提交前

在仓库根目录执行：

```bash
go build ./...
go vet ./...
```

改了 schema 时再执行 `go generate ./schema/...`，并把生成结果一起提交。

## 不要

- 不要把口令、令牌、密钥写进代码、日志或文档。
- 不要为了对齐文档去改已经在用的路由形状。
- 不要在启动时截断或清洗已有业务数据。
