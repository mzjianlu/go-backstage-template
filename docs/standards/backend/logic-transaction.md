# Logic、错误与事务

## Logic

Logic 结构体持有 `httpx.Context` 和 `*svc.ServiceContext`。构造函数是 `NewXxxLogic`。业务方法接收已经校验过的请求指针，返回 DTO 和 `error`。

Logic 可以：

- 查重、判断角色是否存在、决定是否删令牌
- 调用 Dao，并把 `tx` 传进去；不需要事务时传 `nil`
- 关联绑定和清理调用对应关联表 Dao

Logic 不解析 HTTP，不组装 `httpx.DefaultSuccess`。辅助逻辑写在当前文件里，不要抽成同包公共函数。

逻辑按当前需求实现。不为旧数据或旧逻辑保留兼容分支。schema 数据处理同样按新需求，不保留旧结构兼容。

## 错误

系统错误用日志包装，业务错误自己写给前端。写法见 [style.md](style.md)。

```go
exist, err := l.svctx.Dao.User.FindByPhone(ctx, r.Phone)
if err != nil {
    logz.Error("查询用户失败", logz.Err(err))
    return nil, fmt.Errorf("创建用户失败")
}
if exist != nil {
    return nil, fmt.Errorf("手机号已存在")
}
```

- 查询、写入失败先 `logz.Error`，再返回笼统中文。原始错误只在日志里。
- 给前端的句子不使用 `%w`。Handler 会把 `err.Error()` 直接返回。
- 可预期的业务冲突，例如「手机号已存在」，直接返回，不必先打错误日志。

## 事务

Dao 的写方法接收 `*model.Tx`。调用方已经处在事务里就传入该事务，否则传 `nil`，Dao 使用自己的 client。查询、缓存和事务的具体写法见 [data-schema.md](data-schema.md)。

多表必须同时成功时，在 Logic 内开启事务，提交失败要回滚。Handler 不持有 `Tx`。

乐观锁使用 schema 上的 `lock.OptimisticHook()`。更新时走生成的 version 字段，不要在业务里手写覆盖版本。悲观锁用 `lock.Pessimistic` / `lock.PessimisticShare`，必须在事务中查询，SQLite 不支持。

## 缓存

用户等读多写少的数据由 Dao 写 Redis。改密码、禁用、删除、角色菜单变更后，除了清数据缓存，还要按现有 Logic 删除登录令牌。不要只删一半。

## 不要

- 不要在 Logic 里启动 HTTP 服务或连接第二套数据库。
- 不要为了跨域解耦引入事件总线。这个模板没有这层，关联清理写在当前 Logic 里，和现有删除用户、删除角色一样。
- 不要为兼容旧数据或旧逻辑保留分支、回退或双写。schema 数据处理同样按新需求。
