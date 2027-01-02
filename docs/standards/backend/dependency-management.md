# 私有依赖

写业务时先查下面这些库的公开 API，再考虑自己实现。锁定版本只看 `go.mod`，不在这里写升级步骤。

| 模块 | 优先用来做 |
|------|------------|
| `github.com/mzjianlu/tangyuan` | HTTP、配置加载、JWT、日志 |
| `github.com/mzjianlu/gokit` | 校验、密码哈希、路径、JSON |
| `github.com/mzjianlu/go-databasts` | Postgres 连接、ent 字段、事务、雪花 ID |
| `github.com/mzjianlu/go-redis` | Redis 连接与缓存操作 |

## 选用顺序

1. tangyuan、gokit、go-databasts、go-redis 已有公开 API，直接用。
2. 没有，再写在本仓库对应层。
3. 仍不够，才新增别的第三方模块。IP 归属地用 `github.com/lionsoul2014/ip2region/binding/golang` 的 `service` 包，库文件放在 `etc/ip2region`。

这些库带进来的传递依赖，业务代码默认不要直接 import。公开 API 确实不够时，只在用到的文件里引用，范围保持最小。请求校验的通用规则按 gokit 的约定直接用 `ozzo-validation`。

## tangyuan

| 能力 | 包 |
|------|----|
| 启动与路由分组 | `tangyuan/gs` |
| 读取 `etc/config.yml` | `tangyuan/core/conf` |
| 解析请求、统一 JSON | `tangyuan/core/httpx` |
| 签发和解析 JWT | `tangyuan/core/jwt` |
| 日志 | `tangyuan/core/logz` |

数据库和 Redis 不从 tangyuan 取全局客户端，连接放在 `internal/svc`。

## go-databasts

| 能力 | 包 |
|------|----|
| Postgres 配置 | `go-databasts/conf/postgres` |
| 打开数据库 | `go-databasts/ent_database` |
| 事务 | `go-databasts/ent_database` 的 `Transaction` |
| 雪花主键、时间、JSON、锁 | `go-databasts/ent_database/fields/snowflake`、`time`、`json`、`lock` |
| 雪花节点 | 打开数据库时由库按 `Database.Node` 初始化，业务不直接引用 |

服务配置里的 `Database` 就是 `postgres.Config`。连接用 `ent_database.MustNewDatastore`。`Database.Loc` 非空时，timestamp 读写按该时区处理。打开连接时按 `Database.Node` 初始化全局雪花节点。创建记录时由 schema 上的 `snowflake.SnowflakeHook()` 写入主键。乐观锁用 `lock.Optimistic()` 和 `lock.OptimisticHook()`。悲观锁查询用 `lock.Pessimistic`、`lock.PessimisticShare`，必须在事务中使用。

## go-redis

| 能力 | 包 |
|------|----|
| Redis 配置 | `go-redis/conf` |
| 客户端 | `go-redis/client` |

服务配置里的 `Redis` 就是 `conf.Config`，地址字段是 `Addr`。连接用 `client.MustNewRedis`。

## gokit

| 能力 | 包 |
|------|----|
| 请求校验 | `ozzo-validation`、`gokit/validate/ozzorules` |
| 密码哈希 | `gokit/crypto/argon2` |
| 整数与字符串 | 标准库 `strconv` |
| JSON | `gokit/serializable/json` |
| 目录 | `gokit/path/dir` |
| 文件路径与分片数据 | `gokit/path/file` |
| 程序目录 | `gokit/path/program` |

已有密码是 Argon2id，哈希和校验都用 `crypto/argon2`。不要改用 bcrypt 或 scrypt。

通用规则直接用 `github.com/go-ozzo/ozzo-validation/v4`。字符数用 `validation.RuneLength`。空字符串会通过长度校验，必填字段仍要先 `validation.Required`。

手机号、分片数据和值比较用 `gokit/validate/ozzorules`。`ChineseMobile` 会放过空值，必填字段仍要先 `Required`。对外 ID 按字符串做必填校验，列表用 `validation.Each`。列表为空和元素为空分开写提示。`Each` 失败后用 `ozzorules.EachError` 写成从 1 开始的行号提示。分片初始化请求的类型是 `gokit/path/file.Chunk`，校验用 `ozzorules.Chunk`。

资源文件落在 `resources`。拼接用 `gokit/path/file` 的 `RunJoin` 和 `internal/common/constant.ResourcesDir`。`go run` 时根目录是启动时的当前目录，直接运行编译好的程序时是可执行文件所在目录。创建目录仍用 `gokit/path/dir` 的 `Ensure`，不要再包一层。

### JSON

业务和种子里的 JSON 用 `gokit/serializable/json`。

- 嵌入的权限、菜单：`Unmarshal`。
- 数据库 JSON 列的 `Scan`（如 `UserExtra`）同样用 `Unmarshal`。
- 不要在业务里调用 `encoding/json` 的 `Marshal` / `Unmarshal`。JWT 声明里的 `json.Number` 仍用 `encoding/json`，因为 `serializable/json` 没有这个类型。

## logz

日志包是 `github.com/mzjianlu/tangyuan/core/logz`。错误用 `logz.Error("说明", logz.Err(err))`。字段用 `logz.String`、`logz.Int`。不要把错误拼进消息字符串。

按配置装配用 `logz.New`。`Log.Prefix` 为空时不写前缀。

## 不要

- 不要为了去空白、整形转换、拼路径再包一层自己的 util。
- 不要在业务里自己 `json.Marshal`。用法见上面的 JSON。
- 标准库只保留这些库没有的能力，例如文件读写和随机数。
