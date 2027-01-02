# 数据、schema 与 Dao

表结构只写在 schema 里。业务上的查询和写入都进 `internal/dao`。Logic 决定查什么、写什么，以及要不要开事务。

## 改表

表结构只改 `schema/model`。时间、JSON、乐观锁、雪花主键分别用 `github.com/mzjianlu/go-databasts/ent_database/fields` 下的 `time`、`json`、`lock`、`snowflake`。乐观锁字段用 `lock.Optimistic()`，Hook 用 `lock.OptimisticHook()`。

改完后在仓库根目录执行：

```bash
go generate ./schema/...
```

生成物在 `internal/model`。编译失败时回到 schema 改，不要手改生成文件，也不要在生成代码里加查询方法。

字段 `Comment` 只写短名称，不写取值示例。

共享、非表字段的类型放 `internal/common`。枚举用已有的 `internal/common/enum`。

schema 和数据处理按当前需求改。不为旧表结构、旧字段或旧数据保留兼容分支、回退或双写。

## 迁移

没有 Flyway，也没有手写 SQL 迁移目录。进程启动时 `instruct.Migrate` 按当前 schema 建表或改表，并删除多余列和索引。

不要另写脚本直接 `ALTER` 数据库。列宽、索引和可空性都体现在 schema 里，下次启动迁移会处理。

缩短字符串列之前，确认已有数据能放下。例如昵称列宽是 5，库里更长的昵称会导致这次迁移失败。先改数据是人的操作，不由文档或代码在启动时截断。迁移和种子按当前 schema 处理，不为旧数据保留兼容逻辑。

## `etc/casbin`

权限和菜单种子的写法见 [casbin.md](casbin.md)。

## 字符长度

面向中文的字符串用 rune 长度。

- schema：`MinRuneLen`、`MaxRuneLen`。`MaxRuneLen` 同时决定数据库 varchar 的字符数。
- 请求：`validation.RuneLength`。
- 前端：`min` / `max` 与 `maxLength` 使用同一字符数。

昵称是 2 到 5 个字符，列宽为 5。

## Dao 落位

业务代码不直接拿 ent client 查表。一张表一个包，包里是 `Dao`。聚合入口是 `internal/dao/dao.go`，由 `ServiceContext` 构造一次。

| 路径 | 职责 |
|------|------|
| `internal/dao/dao.go` | 汇总各表 Dao，缓存前缀 `SQL:` |
| `internal/dao/<表>` | 该表的查询、写入、清缓存 |

新表要加 Dao 时，在领域包里实现，并挂到 `dao.Dao` 和 `dao.New`。不要在 Logic 里新建 ent client。

主表 Dao 只操作本表。创建方法返回创建后的实体。关联绑定和清理由 Logic 调用对应关联表 Dao。

## 写入与事务

写方法第一个业务参数是 `tx *model.Tx`。注释写明：`tx` 为空时直接使用 client。

```go
func (d *Dao) db(tx *model.Tx) *model.Client {
    if tx != nil {
        return tx.Client()
    }
    return d.client
}
```

- 单表写入，调用方传 `nil`。
- 多表必须同时成功时，调用方 `DB.Client.Tx`，把同一个 `tx` 传给涉及的 Dao 方法，成功后 `Commit`。
- 失败时 `Rollback`。`defer` 只处理 panic 后的回滚，然后继续 `panic`。
- Handler 不持有 `Tx`。

主键由 schema 上的 `snowflake.SnowflakeHook()` 在创建时生成。业务和 Dao 不预先发号，也不调用 `SetID`。雪花节点来自 `Database.Node`，连接数据库时由库初始化。不依赖数据库自增。

## 查询

- 找不到记录用 `model.IsNotFound`，对调用方返回 `nil, nil`。不要把「没有这条数据」当成系统错误。
- 唯一约束冲突用 `model.IsConstraintError`。Logic 把它变成中文业务错误，例如「手机号已存在」。Dao 只返回 ent 或驱动错误。
- 列表没有行时返回空切片，不返回 `nil` 切片。
- 单表条件放在 Dao 里。不要在 Logic 里拼 SQL。
- 分页没有指定排序时，默认按创建时间倒序。表没有创建时间字段时不排序。
- 需要锁行时，在事务里用 `lock.Pessimistic` 或 `lock.PessimisticShare`。SQLite 不支持。

关联查询不要 JOIN。

- schema 不写 `Edges`。`UserRole`、`RoleMenu`、`RolePermission` 只保留外键列。
- 先查中间表，抽出对方主键，再用 `IDIn` 查目标表。
- 分页先对主表计数和 `LIMIT`，再按本页主键用上面的方式补关联。这样一条主记录不会因为多行关联被拆成多页。
- 不要写 `JOIN` 或 `LEFT JOIN`。不要用 ent 的 `QueryXxx`、`WithXxx`，也不要用 `sql.Selector` 把关联表拼进同一次查询。

读方法使用请求的 `context.Context`，不要另起 `context.Background()`。

## 缓存

读多写少、按主键取整份 DTO 的查询走 Redis `SetSql`。键是 `缓存前缀 + 调用方名 + 主键`。

- 未命中时在回调里查库并回写，过期时间跟该 Dao 现有字段一致。
- 缓存不可用时返回错误，不绕过缓存直接打数据库。
- 写入、状态切换、关联覆盖之后删对应缓存。按 ID 用 `DelCacheByID`，整表失效用 `DelCache`。
- `client.ErrNotReady` 表示缓存没启用，删除时当作空操作。

登录令牌不是这套 SQL 缓存。改密码、禁用、删除用户时，除了 `DelCacheByID`，还要按现有 Logic 删令牌。更新密码只接收已经哈希的字符串，不要把明文写进日志。

## 参考

| 文件 | 看什么 |
|------|--------|
| `schema/model` | 表字段与长度 |
| `internal/svc/instruct/migrate.go` | 启动迁移 |
| `internal/dao/user/userDao.go` | `db`、创建、分页、`SetSql`、按 ID 删缓存 |
| `internal/logic/user/createUserLogic.go` | 创建用户后绑定角色，约束错误转成中文 |
| `internal/logic/init/createInitLogic.go` | 事务的开启、回滚和提交 |
