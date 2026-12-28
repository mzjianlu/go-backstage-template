# 接口与 Handler

## Handler 做什么

一个 Handler 文件对应一个路由处理函数。函数接收 `*svc.ServiceContext`，返回 `httpx.HandlerFunc`。

顺序固定：

1. `httpx.ParsePost` 或对应的解析方法绑定请求。
2. 解析失败时 `httpx.Error`，HTTP 状态仍是 200。
3. `NewXxxLogic(c, svctx)` 后调用业务方法。
4. 业务错误同样 `httpx.Error(err.Error(), nil)`。
5. 没有特殊说明时，成功用 `httpx.DefaultSuccess`，分页用 `httpx.DefaultSuccessPage`。需要自定义提示时再用 `httpx.Success` / `SuccessPage`，并传入 `TypeSuccess`。

Handler 不写查询、哈希、事务。辅助逻辑写在当前文件里，不要抽成同包公共函数。

## 路由

路由只在 `internal/handler/routes.go` 注册，使用 tangyuan 的链式 `Group`。

公开接口和只登录的接口各用一个空前缀分组。其余接口按模块前缀建组，并挂 JWT、操作日志和 Casbin。分组上的根路径写 `/`，不要写空字符串。同一分组内先按路径字符串排序，路径相同再按方法名排序：`DELETE`、`GET`、`POST`、`PUT`。

| 分组 | 条件 |
|------|------|
| `public` | 不校验登录 |
| `authed` | 只挂 JWT |
| 模块前缀，如 `/role`、`/user`、`/loginLog`、`/operationLog` | JWT 之后挂操作日志，再挂 Casbin |

新增接口放进对应分组，并按上面的顺序插入。不要在 Handler 里再判断一次令牌。

`POST /login` 仍注册在 `public`。登录日志用 `gs.WithMiddleware` 挂在这一条路由上，不单独建组。

路径沿用现在的资源名：`/user`、`/role`、`/file`、`/loginLog`、`/operationLog`。动作区分用 HTTP 方法和已有的 `/disable`、`/enable`、`/page`、`/bulk`，不要另起一套动词风格。

## 响应

业务 JSON 含 `code`、`type`、`message`、`data`：

| 字段 | 取值 | 构造 |
|------|------|------|
| `code` | `0` 成功，`-1` 错误 | 成功用 `httpx.DefaultSuccess` / `DefaultSuccessPage`，错误用 `httpx.Error` |
| `type` | `0` 信息，`1` 成功，`2` 警告，`3` 错误 | 默认成功写成 `TypeSuccess`，错误由 `httpx.Error` 写成 `TypeError` |

框架和中间件返回的 401、403、404 是纯文本。业务 Handler 不要模仿成纯文本。

读文件的 `GET /file/:name` 直接写文件内容，不套 JSON。

## 校验

请求类型放在 `internal/types/req/<领域>`，导出方法 `Validate() error`。通用规则用 `ozzo-validation`，kit 规则用 `gokit/validate/ozzorules`。

- 必填用 `validation.Required`。
- 字符数用 `validation.RuneLength`，不用按字节计的 `validation.Length`，除非字段本来就是字节长度。
- 手机号用 `ozzorules.ChineseMobile`。
- 对外 ID 是字符串，必填时用 `validation.Required`。列表用 `validation.Each` 校验元素，元素必填时再加 `Required`。
- 列表为空和元素为空用不同文案，例如「用户列表不能为空」和「用户不能为空」。`Each` 失败后用 `ozzorules.EachError` 转成「第N行」提示，行号从 1 开始。
- 角色编码用 `is.Alpha`，只允许英文字母。
- 空字符串在 `RuneLength`、`ChineseMobile` 里会通过，所以必填字段仍要先 `Required`。

错误文案是中文，例如「昵称需要2到5个字符」。

## 参考

`internal/handler/user/createUserHandler.go`
