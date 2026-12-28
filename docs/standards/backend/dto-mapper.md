# DTO 与 Mapper

## 三种类型

| 种类 | 位置 | 用途 |
|------|------|------|
| 请求 | `internal/types/req/<领域>` | 入参，带 `Validate` |
| 响应 DTO | `internal/dto/<领域>` | 返回给前端的字段 |
| 映射 | `internal/mapper/<领域>` | 从 ent model 填 DTO |

请求类型不要直接当响应返回。model 不要直接交给 Handler。

对外 ID 用十进制字符串。库内和雪花节点使用 `int64`。转换用标准库 `strconv` 的 `FormatInt`。

结构体字段使用 `json` 标签，与现有请求保持蛇形或已有名字，不要同一资源两套字段名。

## 谁来映射

Dao 查询后调用 mapper，把 DTO 返回给 Logic。创建方法返回实体，由 Logic 再转成 DTO。Handler 不碰 model。

Logic 里字段已经在手上、没有再查 model 时，可以直接组装 DTO。创始人初始化和合并分片是这种写法。

## Mapper

DTO 和 Mapper 都按领域分包，例如 `internal/dto/user`、`internal/mapper/user`。引用时用别名，例如 `userDto`、`userMapper`。

单条转换函数沿用现有名字 `XxxConverDto`，例如 `UserConverDto`、`RoleConverDto`、`MenuConverDto`。列表或树用 `XxxFromModels`，例如 `UserMenusFromModels`、`MenuTreeFromModels`。

- model 为 nil 时返回零值。
- 切片入参为 nil 时改成空切片。菜单节点的 `Children` 同样给空切片，避免 JSON 变成 `null`。
- 列表里的 nil 元素跳过。
- 对外展示的时间都用 `timeconv.FormatDateTime`，格式是 `time.DateTime`。
- 用户其他信息按库里的 `extra` 原样放进 DTO，不要拆成顶层字段。
- 菜单树按 `parent_id` 组装，根是 `0`。入参先按 `sort` 升序，同级顺序才稳。

## 不要

- 不要在 Handler 里逐个字段从 model 拷到 map。
- 不要把密码哈希放进 DTO。
- 不要为了隐藏某个字段在 JSON 里返回空对象代替错误。
