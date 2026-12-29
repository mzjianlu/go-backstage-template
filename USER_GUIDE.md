# 使用说明

## 准备

需要 Go 1.27+、PostgreSQL 和 Redis。编辑 `etc/config.yml`。登录地点依赖 `etc/ip2region` 下的 `ip2region_v4.xdb` 和 `ip2region_v6.xdb`，启动时加载。

- `Database` 使用 Postgres 字段：`Host`、`Port`、`User`、`Password`、`Database`、`SSLMode`、`Loc`、`Node`。
- `Database.Loc` 是 timestamp 读写时区，当前为 `Asia/Shanghai`。空值不设置。
- `Database.Node` 是雪花节点号，范围 `0` 到 `1023`。多实例时每个进程用不同值。
- `Redis` 使用 `Addr`，形如 `127.0.0.1:6379`。
- `Jwt.Secret` 至少 8 个字符。生产环境改掉示例口令和密钥。

未写进文件的 HTTP 项使用汤圆默认值：超时 `30000` 毫秒，最大连接 `1024`，请求体上限 `10485760` 字节。

## 启动

在仓库根目录执行：

```bash
go run .
```

默认监听 `http://localhost:8080`。启动时会迁表。没有创始人时灌入超管角色、权限和菜单。已有创始人时按 `etc/casbin` 同步权限和菜单。

## 初始化

公开接口：

| 方法 | 路径 | 作用 |
|------|------|------|
| `POST` | `/init` | 创建创始人并绑定 `ADMIN` 角色。请求只需要手机号和昵称，初始密码是 `123456` |
| `GET` | `/init/status` | 检查初始化状态。返回创始人枚举：`0` 否，`1` 是 |
| `POST` | `/login` | 登录，返回访问令牌和刷新令牌 |
| `POST` | `/refresh/token` | 刷新令牌 |

其余接口需要 `Authorization: Bearer <访问令牌>`。用户、角色、登录日志和操作日志还要过 Casbin。登录日志分页是 `POST /loginLog/page`，操作日志分页是 `POST /operationLog/page`。这两个分页都只接收页码和每页条数。创始人可以看全部登录记录和操作记录，其他人只能看自己的。

## 内置数据

- 种子里的角色编码是 `ADMIN`，并标记为系统默认。系统默认角色不能删除、禁用，也不能改名称、描述或菜单。
- 创始人由初始化接口创建。不能被别人删除、编辑或禁用。

## 文件上传

分片上传和读取文件都需要登录，不走 Casbin。文件写到 `resources`，根目录与日志相同：在仓库根目录执行 `go run .` 时就是仓库根目录，直接运行编译好的程序时是该程序所在目录。

| 方法 | 路径 | 作用 |
|------|------|------|
| `GET` | `/file/:name` | 读取已上传文件 |
| `POST` | `/file/chunk/init` | 初始化分片 |
| `POST` | `/file/chunk` | 上传一片 |
| `GET` | `/file/chunk/:hash` | 查询已上传分片 |
| `POST` | `/file/chunk/merge` | 合并并写入文件记录 |
