# 系统架构

go-backstage-template 是后台管理模板的后端。它提供登录、初始化、用户、角色、菜单和文件接口。

## 分层

```text
handler    解析请求、调用 Logic、写响应
logic      业务判断与编排
dao        ent 查询与写入，可选事务
model      ent 生成代码，不手改
schema     表结构的唯一手写来源
```

依赖只向下走：Handler 调 Logic，Logic 调 Dao，Dao 使用生成的 model。Logic 不反向依赖 Handler。

```mermaid
graph TB
    H[handler]
    L[logic]
    D[dao]
    M[internal/model]
    S[schema]

    H --> L --> D --> M
    S -->|go generate| M
```

进程入口是 `main.go`。它读取 `etc/config.yml`，创建 HTTP 服务和 `ServiceContext`，加载 Casbin，再注册路由。

`ServiceContext` 持有配置、数据库、Dao、Redis、权限对象和 IP 归属地查询。数据库和 Redis 在这里建立连接。IP 归属地库从 `etc/ip2region` 加载。连接数据库时按 `Database.Node` 初始化全局雪花节点。创建记录时由 schema 上的 `SnowflakeHook` 写入主键。

## 启动时的数据

`NewServiceContext` 里会做一次启动处理，顺序固定：

1. 按 schema 创建或补齐表，并去掉多余列和索引。
2. 还没有创始人：目录数据已存在则先清空角色、权限、菜单及其关联，再灌入种子。不清用户。
3. 已有创始人：按嵌入的 JSON 同步权限和菜单，并清 SQL 缓存。不清登录令牌。
4. 加载 Casbin 策略后才对外提供接口。

种子只包含超管角色、权限和菜单。创始人在 `POST /init` 创建，并绑到超管角色。

## 鉴权

```mermaid
sequenceDiagram
    participant C as 调用方
    participant P as 公开路由
    participant J as JWT
    participant B as Casbin
    participant L as Logic

    C->>P: 登录、刷新、初始化
    C->>J: Authorization Bearer
    J->>J: 解析访问令牌并比对 Redis
    J->>L: 当前用户、菜单、改密码、读文件、分片上传
    J->>B: 用户、角色与登录日志
    B->>L: 操作日志匹配后校验策略，再进入业务
```

路由定义在 `internal/handler/routes.go`。公开和只登录的接口各一组，其余按模块分组：

| 分组 | 中间件 | 例子 |
|------|--------|------|
| 公开 | 无；`POST /login` 另挂登录日志 | `POST /login`、`POST /refresh/token`、`POST /init`、`GET /init/status` |
| 已登录 | JWT | `GET /menu/tree`、`GET /user/current`、`GET /file/:name`、分片上传 |
| `/user`、`/role`、`/loginLog`、`/operationLog` | JWT、操作日志和 Casbin | 用户与角色的增删改查，登录日志和操作日志分页 |

访问令牌和刷新令牌存在 Redis，键按用户 ID。退出、改密码、禁用用户时删除这对令牌。

业务成功和失败都走 JSON：`code` 为 `0` 成功，`-1` 错误，`1` 警告。JWT 和 Casbin 拒绝时是纯文本，不是这套 JSON。

## 内置边界

- 系统默认角色不能删除、禁用，也不能改名称、描述或菜单。种子里的超管角色编码是 `ADMIN`。
- 创始人不能被删除、编辑或禁用。改自己的资料和密码不受这条限制。
- 登录日志分页只按当前用户决定范围，不接收额外查询条件。创始人不限制登录人 ID，其他人用上下文里的用户 ID。
- 操作日志分页只按当前用户决定范围，不接收额外查询条件。创始人不限制操作人 ID，其他人用上下文里的用户 ID。

## 业务模块

| 域 | 路由前缀 | 数据 |
|----|----------|------|
| 登录与菜单 | `/login`、`/menu/tree`、`/logout` | 用户、Redis 令牌、`login_logs` |
| 登录日志 | `/loginLog` | `login_logs` |
| 操作日志 | `/operationLog` | `operation_logs` |
| 初始化 | `/init` | 创始人用户 |
| 用户 | `/user` | `users`、`user_roles` |
| 角色 | `/role` | `roles`、`role_menus`、`role_permissions` |
| 文件 | `/file` | `files`，磁盘在 `resources/file` |

用户、角色、权限、菜单的关系是：用户对角色，角色对权限，角色对菜单。权限和菜单的初始内容在 `etc/casbin/`，模型、权限和菜单都编译进二进制。

## 持久化

- 表结构写在 `schema/model`。
- `go generate ./schema/...` 生成 `internal/model`。
- 启动时由 ent 迁移把库对齐到 schema，没有单独的 SQL 迁移目录。
- 数据库配置使用 `go-databasts` 的 Postgres 配置。Redis 配置使用 `go-redis` 的 `Addr`。
- 主键是雪花 ID。用户昵称列宽为 5 个字符，最短 2 个字符由校验保证。
- 操作日志表是 `operation_logs`。权限资源上的 `log` 决定对应接口要不要记操作日志。
