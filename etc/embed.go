package etc

import _ "embed"

// 固定资源，编译时嵌入程序，不随工作目录读取。

//go:embed casbin/model.conf
var Model []byte

//go:embed casbin/permissions.json
var Permissions []byte

//go:embed casbin/menus.json
var Menus []byte
