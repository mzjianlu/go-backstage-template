# 目录与命名

## 依赖方向

```text
internal/common
schema/model
    -> go generate -> internal/model
internal/dao 使用 model、dto、mapper
internal/logic 使用 dao、dto、types
internal/handler 使用 logic、types
internal/svc 组装以上依赖
main 只负责加载配置和启动
```

下层不引用 Handler。`internal/common` 只放枚举和与存储无关的共享类型。

## 目录

| 路径 | 放什么 |
|------|--------|
| `main.go` | 进程入口 |
| `etc` | `config.yml`、嵌入的权限和菜单 JSON、`ip2region` 归属地库 |
| `schema/model` | ent Schema |
| `internal/config` | 配置结构体 |
| `internal/handler` | 按领域分包的 Handler，路由集中在 `routes.go` |
| `internal/logic` | 与 Handler 同领域的业务 |
| `internal/dao` | 按表或聚合的数据访问 |
| `internal/dto` | 按领域分包，返回给前端的结构 |
| `internal/mapper` | 按领域分包，model 转 DTO |
| `internal/types/req` | 请求体，含 `Validate` |
| `internal/types/resp` | 少数不进 dto 的响应 |
| `internal/middleware` | JWT、Casbin、登录日志、操作日志 |
| `internal/svc` | 连接、权限、IP 归属地、启动迁移 |
| `internal/utils` | 全站通用、与具体业务无关的函数。分片临时目录也放这里 |
| `internal/common` | 状态、菜单类型等枚举 |

## 文件

- Handler：`createUserHandler.go` 这种「动作 + 资源 + Handler」。
- Logic：同一动作的 `createUserLogic.go`，类型名 `CreateUserLogic`。
- Logic 和 Handler 的辅助逻辑写在当前文件里。不要抽成同包公共函数，也不要另放一个文件给多个接口共用。
- 包注释一两句，说明这个包做什么。
- 导出的类型、函数、方法要有中文注释，写功能和关键约束，不写调用故事。

## 参考

| 文件 | 路径 |
|------|------|
| 路由 | `internal/handler/routes.go` |
| 创建用户 | `internal/handler/user/createUserHandler.go` |
| 用户 Logic | `internal/logic/user/createUserLogic.go` |
| 用户 Dao | `internal/dao/user/userDao.go` |
| 启动 | `internal/svc/servicecontext.go` |
