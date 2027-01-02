# etc/casbin

这个目录只有三份文件。新增受 Casbin 保护的接口时，改 `permissions.json` 和 `menus.json`。`model.conf` 只描述匹配方式，不在里面逐条写接口。

| 文件 | 怎么加载 | 作用 |
|------|----------|------|
| `model.conf` | `etc/embed.go` 编译进程序 | 请求如何匹配策略 |
| `permissions.json` | `etc/embed.go` 编译进程序 | 接口权限 |
| `menus.json` | `etc/embed.go` 编译进程序 | 菜单树 |

改 JSON 或 `model.conf` 后要重新编译。两份 JSON 都不能是空数组，否则启动失败。种子里不要写用户口令。

没有创始人且库里已有角色、权限或菜单时，先清空这三张表及其关联再灌种，不清用户和文件。已有创始人时按 JSON 同步：权限匹配 `code`，菜单匹配 `path`。超管角色会绑上全部权限和菜单。

## 新增一个受控接口

按这个顺序写。

1. 路由放进 `internal/handler/routes.go` 里带 Casbin 的模块分组，例如 `/role`、`/user`。
2. 在 `permissions.json` 增加或补上一条权限，`resources` 里的路径和方法与路由一致。
3. 在 `menus.json` 给对应按钮填同一个 `permission`。目录和菜单页面可以不填。

只改菜单、不改 `permissions.json`，接口策略不会变。挂在 `public` 或 `authed` 上的路由即使写进 JSON 也不会被 Casbin 校验，例如 `PUT /user/password`。白名单接口不必写入。

## `permissions.json`

顶层是数组。一项是一条权限，一条权限可以覆盖多个接口。

| 字段 | 写法 |
|------|------|
| `code` | 权限编码，全文件唯一。形如 `user:create`，菜单用它关联 |
| `name` | 显示名称，例如「创建用户」 |
| `resources` | 至少一条 |
| `resources[].name` | 这条接口的完整名称，例如「删除用户」「批量删除用户」 |
| `resources[].resource` | 路径，与 `routes.go` 注册后的完整路径一致，例如 `/user`、`/user/bulk` |
| `resources[].action` | HTTP 方法，与路由上的方法相同。增一般是 `POST`，删是 `DELETE`，改是 `PUT`，查是 `GET` 或 `POST` |
| `resources[].log` | 是否记录操作日志。`true` 记录，`false` 不记录 |

`code`、`name`、每条 `resources[].name`、`resource` 和 `action` 都不能空。`log` 必须写出 `true` 或 `false`。装入 Casbin 时，一条 resource 变成一条策略：角色编码、路径、方法。`resources[].name` 和 `log` 不进入策略。角色或权限被禁用时不装入。路径参数写成 `:name` 这种片段，匹配用 `keyMatch2`。

同一资源的权限按增、删、改、查排列，编码后缀依次是 `create`、`delete`、`update`、`get`。同一个动作的多个接口放在同一条权限的 `resources` 里，不要拆成多个 `code`。完成该动作还要调用的关联接口也写进同一条权限，例如用户查询、创建、更新都要带上 `GET /role/selector`。同一接口可以出现在多条权限里。

```json
[
  {
    "code": "user:create",
    "name": "创建用户",
    "resources": [
      { "name": "创建用户", "resource": "/user", "action": "POST", "log": true },
      { "name": "获取角色选择器列表", "resource": "/role/selector", "action": "GET", "log": false }
    ]
  },
  {
    "code": "user:delete",
    "name": "删除用户",
    "resources": [
      { "name": "删除用户", "resource": "/user", "action": "DELETE", "log": true },
      { "name": "批量删除用户", "resource": "/user/bulk", "action": "DELETE", "log": true }
    ]
  },
  {
    "code": "user:update",
    "name": "更新用户",
    "resources": [
      { "name": "更新用户", "resource": "/user", "action": "PUT", "log": true },
      { "name": "禁用用户", "resource": "/user/disable", "action": "POST", "log": true },
      { "name": "启用用户", "resource": "/user/enable", "action": "POST", "log": true },
      { "name": "获取角色选择器列表", "resource": "/role/selector", "action": "GET", "log": false }
    ]
  },
  {
    "code": "user:get",
    "name": "获取用户",
    "resources": [
      { "name": "获取用户分页", "resource": "/user/page", "action": "POST", "log": false },
      { "name": "获取角色选择器列表", "resource": "/role/selector", "action": "GET", "log": false }
    ]
  }
]
```

## `menus.json`

顶层是数组，用 `children` 嵌套。`path` 全表唯一，同步时当作匹配键。同级按 `sort` 从小到大排。

| 字段 | 写法 |
|------|------|
| `name` | 菜单名称 |
| `type` | `1` 目录，`2` 菜单，`3` 按钮，`4` 外链 |
| `path` | 前端路径。目录如 `/system`，菜单如 `/system/users`，按钮如 `/system/users/create` |
| `permission` | 按钮必填，必须是 `permissions.json` 里已有的 `code`。目录、菜单、外链可以不写 |
| `sort` | 同级排序，从 1 起 |
| `children` | 子节点。没有子节点就省略 |

`name`、`path`、`type` 必填。`type` 只能是上面四个数。按钮没有 `permission`，或编码在权限种子里不存在，启动会失败。

同一菜单下的按钮也按增、删、改、查排，`sort` 从 1 起跟着这个顺序：

```json
[
  {
    "name": "创建用户",
    "type": 3,
    "path": "/system/users/create",
    "permission": "user:create",
    "sort": 1
  },
  {
    "name": "删除用户",
    "type": 3,
    "path": "/system/users/delete",
    "permission": "user:delete",
    "sort": 2
  },
  {
    "name": "更新用户",
    "type": 3,
    "path": "/system/users/update",
    "permission": "user:update",
    "sort": 3
  },
  {
    "name": "查询用户",
    "type": 3,
    "path": "/system/users/get",
    "permission": "user:get",
    "sort": 4
  }
]
```

菜单决定前端能看见什么，不代替 Casbin。保存角色菜单时，按这些按钮上的 `permission` 覆盖该角色的接口权限。

## `model.conf`

主体、路径、方法三元组。多条策略里有一条允许即通过。运行中的策略来自数据库里的角色权限，不来自这个文件里的条目。新增接口不要改这份文件。
