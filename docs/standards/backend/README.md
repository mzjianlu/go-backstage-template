# 后端规范

这是后端约定的入口。细节在同目录的专题文档里。

## 适用范围

适用于新增的后端代码，以及这次正在改的后端代码。旧代码没有完全遵守时，不要把它当成新代码的模板。

写某个领域时，先看同层已有文件。用户创建可以参考 `internal/logic/user/createUserLogic.go` 和 `internal/handler/user/createUserHandler.go`，但不要为了对齐把简单逻辑写复杂。

## 专题

| 主题 | 文档 |
|------|------|
| 目录、命名、依赖方向 | [project-structure.md](project-structure.md) |
| 字符串 | [style.md](style.md) |
| 私有依赖 | [dependency-management.md](dependency-management.md) |
| Handler、路由、响应 | [api-handler.md](api-handler.md) |
| Logic、错误、事务 | [logic-transaction.md](logic-transaction.md) |
| 数据、schema 与 Dao | [data-schema.md](data-schema.md) |
| 权限与菜单种子 | [casbin.md](casbin.md) |
| 请求、DTO 与 Mapper | [dto-mapper.md](dto-mapper.md) |
| 鉴权、两种权限、白名单 | [security.md](security.md) |

## 结构

```text
handler -> logic -> dao -> model
                ^
              schema 经 go generate 生成 model
```

- Handler 只做解析、调用 Logic、按统一 JSON 回写。
- 业务判断放在 Logic。关联绑定和清理也在 Logic 里编排。逻辑和 schema 数据处理按当前需求实现，不为旧数据或旧逻辑保留兼容。
- 跨表写入的事务边界在 Logic 传入的 `tx`。Handler 不开启事务。
- `internal/model` 是生成代码，不写业务。

## 实现

- 一个请求一个 Handler 文件、一个 Logic 文件，命名跟现有文件一致。
- 请求体在进入 Logic 前完成 `Validate()`。
- 业务失败返回自己写的中文 `fmt.Errorf`，不使用 `%w`。
- 系统错误用 `logz.Error` 记下原始错误，再返回笼统中文。详情看日志。
- 成功和业务失败的 HTTP 状态使用 `200`，用 `httpx.DefaultSuccess` / `httpx.Error` 区分。鉴权中间件的 401、403 保持纯文本。
- 新主键由 schema 上的 `snowflake.SnowflakeHook()` 生成。
- JSON 编解码见 [dependency-management.md](dependency-management.md)。密码哈希用 `gokit/crypto/argon2`。
- 外部字符串保持原样。详见 [style.md](style.md)。

## 必须

- [ ] 新接口按领域落在 `handler`、`logic`、需要时还有 `dao`
- [ ] 请求类型实现 `Validate`，并在 Handler 解析后调用
- [ ] 写操作的事务不在 Handler 里开启
- [ ] 返回给前端的错误是中文，且不包含 SQL 或内部路径
- [ ] 日志不写出口令、令牌和密钥
- [ ] schema 变更后执行 `go generate`，不手改 `internal/model`
- [ ] 新依赖先查 tangyuan、gokit、go-databasts、go-redis 是否已有

## 不要

- [ ] 不要手改 `internal/model`
- [ ] 不要在业务里直接 import kit 或 tangyuan 的传递依赖，除非公开 API 不够。请求校验的通用规则按 gokit 约定直接用 `ozzo-validation`
- [ ] 不要用 `null` 式的空错误假装成功；没有数据就返回明确的业务错误或空集合
- [ ] 不要把只在一个包里用的函数抽到 `internal/utils`
- [ ] 不要为了对齐文档去改已经跑着的路由形状
- [ ] 不要对外部字符串做去空白、大小写转换或拆开再拼接
- [ ] 不要为兼容旧数据、旧逻辑或旧 schema 保留分支、回退或双写
