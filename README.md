# go-backstage-template

后台管理模板后端。提供登录、初始化、用户、角色、菜单和文件接口，内置 RBAC。

模块路径：`github.com/mzjianlu/go-backstage-template`。

[架构](docs/ARCHITECTURE.md) · [使用说明](USER_GUIDE.md) · [给 Agent 的说明](AGENTS.md)

## 是什么

这是一套可扩展的后台 API 模板。管理员通过初始化创建创始人，创始人绑定内置超管角色。之后可以管理用户、角色、菜单和上传文件。

| 类别 | 能力 | 说明 |
|------|------|------|
| 身份 | 登录与刷新 | JWT 访问令牌和刷新令牌存在 Redis |
| | 初始化 | 只创建一次创始人，并绑定 `ADMIN` |
| 权限 | 用户 / 角色 / 菜单 | Casbin 控制用户和角色管理接口 |
| | 内置边界 | `ADMIN` 角色和创始人不能被删改或禁用 |
| 文件 | 分片上传 | 合并后写到 `resources`，目录规则与日志相同 |

## 架构

三层业务代码，外加生成的数据模型：

1. **Handler**：解析请求并写统一 JSON。
2. **Logic**：业务判断。创始人、超管角色这类边界放在这里。
3. **Dao**：ent 读写。需要事务时由 Logic 传入 `tx`。

表结构只写在 `schema/model`，用 `go generate` 生成 `internal/model`。启动时按 schema 迁表，并灌入或同步 `etc/casbin` 里的权限和菜单。

细节见 [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)。编码约定见 [docs/standards/README.md](docs/standards/README.md)。

## 技术栈

| 组件 | 说明 |
|------|------|
| Go 1.27+ | 语言与工具链 |
| [tangyuan](https://github.com/mzjianlu/tangyuan) | HTTP、配置、JWT、日志 |
| [gokit](https://github.com/mzjianlu/gokit) | 校验、雪花 ID、Argon2、路径、JSON |
| [go-databasts](https://github.com/mzjianlu/go-databasts) | Postgres 连接、ent 字段、事务 |
| [go-redis](https://github.com/mzjianlu/go-redis) | Redis |
| ent | Schema 生成 `internal/model` |
| Casbin | RBAC |

## 快速开始

需要本机 PostgreSQL 和 Redis。按 [USER_GUIDE.md](USER_GUIDE.md) 填写 `etc/config.yml` 后，在仓库根目录执行：

```bash
go run .
```

接口地址：`http://localhost:8080`。

公开接口：`POST /login`、`POST /refresh/token`、`POST /init`、`GET /init/status`。读取文件 `GET /file/:name` 需要登录。
