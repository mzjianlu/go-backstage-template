# AGENTS.md

在本仓库改代码前先看这里。回复使用简体中文。

## 1. 项目

go-backstage-template 是后台管理模板的后端。模块路径是 `github.com/mzjianlu/go-backstage-template`。改动前先看对应目录和 `docs/standards`。

| 模块 | 路径 | 职责 |
|------|------|------|
| 入口与配置 | `main.go`、`etc/`、`internal/config/` | 读配置、组装依赖、注册路由 |
| 业务 | `internal/handler/`、`internal/logic/`、`internal/dao/` | 一个请求一个 Handler 和一个 Logic |
| 数据模型 | `schema/`、`internal/model/` | 只改 schema，再生成 model |
| 启动数据 | `internal/svc/instruct/` | 迁表、种子、权限菜单同步 |
| 文档 | `docs/` | 架构与编码规范 |

## 2. 先读哪些文档

编码约定写在 `docs/standards`。文档和代码不一致时，以代码和最新规范为准，并指出差异。

| 文档 | 路径 |
|------|------|
| 规范索引 | `docs/standards/README.md` |
| 后端规范 | `docs/standards/backend/README.md` |
| 系统架构 | `docs/ARCHITECTURE.md` |
| 使用说明 | `USER_GUIDE.md` |

## 3. 怎么改

这些原则约束 Agent 在本仓库里怎么干活。改动保持聚焦，沿用邻近实现，行为有变化时做必要验证。

- 先读相关规范和邻近实现，再动手。
- 逻辑和 schema 数据处理按当前需求实现，不为旧数据或旧逻辑保留兼容分支。
- 只改任务相关的文件，不做无关重构。
- 不要撤回用户或其他 Agent 已经改过、且与本次任务无关的内容。
- 文档和代码不一致时，以代码和最新规范为准，并指出差异。
- 接口、数据库、权限或配置解析有行为变化时，用能核对的方式验证。
- 改完后按 `docs/standards` 里的后端约定看一遍，并说明还没验证的部分。

## 4. 常用命令

在仓库根目录执行。选和改动范围匹配的最小检查。

| 命令 | 作用 | 何时用 |
|------|------|--------|
| `go build ./...` | 确认能编译 | 改了 Go 代码 |
| `go vet ./...` | 静态检查 | 后端改动 |
| `go generate ./schema/...` | schema 变更后重新生成 `internal/model` | 改了 `schema/model` |
| `git diff --check` | 看空白和补丁格式 | 只改文档或小改动 |

`go run .` 由用户自己启动。不要为了验证去启动长期运行的服务。

## 5. 限制

这些限制优先于一般习惯。不确定的破坏性操作先问用户。

- 不要启动 Go 服务。
- 不要直接改数据库。表结构在下次启动迁移时按 schema 处理。
- 不要提交或推送，除非用户明确要求。
- 用户要求提交时，说明用简要中文，写为什么改。
- 不要手改 `internal/model`。
- 不要在回复、日志或文档里写出完整口令、令牌、密钥或连接串。
- 不要使用可能等待交互输入的命令。
- 不要执行用户没有明确要求的破坏性 git 操作。
