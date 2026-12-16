# 风格

字符串处理对齐汤圆：外部传入的字符串保持原样，不添加任务本身不需要的字符串操作。

## 字符串

- 不去空白。昵称、手机号、密码、文件名、目录、密钥不要调用 `TrimSpace`。
- 不改大小写。不要调用 `ToLower`、`ToUpper`。
- 不先拆开再自己拼回去。路径、扩展名用 `gokit/path/dir` 和 `gokit/path/file`，不要 `strings.Split` 之后再 `Join`。
- 只有目标 API 规定了固定字面量时，才做那一次对应转换。例如 Casbin 的方法就是路由上的 `GET`、`POST`，不要先转成小写再比较。

入参已经在 `Validate` 里按约定校验过的，Logic 和 Dao 里不要再做同类清洗。

```go
if r.Nickname == "" {
    return fmt.Errorf("昵称不能为空")
}
```

```go
// 不在校验前去掉空白或改大小写。
nickname := strings.TrimSpace(r.Nickname)
if strings.ToLower(nickname) == "" {
    return fmt.Errorf("昵称不能为空")
}
```

拒绝非法文件名是在判断，不是在清洗。`filepath.Base` 取最后一段，以及拒绝 `.`、`..` 和带斜杠的名字，按现有上传代码保持。不要顺手把名字改成小写或去掉空格后再入库。

## 错误

系统错误和业务错误分开。

系统错误留在日志里。出错时用 `logz.Error` 记下说明和原始错误，不要把驱动、SQL 或内部路径返回给上一层：

```go
rows, err := query(ctx)
if err != nil {
    logz.Error("查询用户失败", logz.Err(err))
    return nil, fmt.Errorf("查询用户失败")
}
```

同一处有多个系统错误时，用多个 `%w` 包进同一次日志，仍然不交给前端：

```go
logz.Error("写入文件失败", logz.Err(fmt.Errorf("%w: %w", copyErr, closeErr)))
return fmt.Errorf("写入文件失败")
```

业务层返回给前端的句子自己写，使用不带 `%w` 的 `fmt.Errorf`。可预期的冲突直接返回，不必打错误日志：

```go
return fmt.Errorf("手机号已存在")
```

Handler 会把 `err.Error()` 原样给前端。业务句子里不要带系统错误原文。排障看日志。
