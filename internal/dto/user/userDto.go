package user

import (
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/common/types"
)

// UserMenuDto 登录用户可见菜单，仅含前端展示与鉴权所需字段。
type UserMenuDto struct {
	Name string        `json:"name"`
	Type enum.MenuType `json:"type"`
	Path string        `json:"path"`
	Sort int           `json:"sort"`
}

// FounderDto 创始人用户。没有创始人时接口数据为空。
type FounderDto struct {
	ID       string          `json:"id"`
	Nickname string          `json:"nickname"`
	Phone    string          `json:"phone"`
	Extra    types.UserExtra `json:"extra"`
}

// UserDto 用户对外传输对象。Roles 为角色编码，RoleIDs 为角色主键，Menus 为各角色菜单去重后的列表，PermissionCodes 为接口权限编码。
type UserDto struct {
	ID              string          `json:"id"`
	Nickname        string          `json:"nickname"`
	Phone           string          `json:"phone"`
	Extra           types.UserExtra `json:"extra"`
	Roles           []string        `json:"roles"`
	RoleIDs         []string        `json:"role_ids"`
	Menus           []UserMenuDto   `json:"menus"`
	PermissionCodes []string        `json:"permission_codes"`
	Status          enum.Status     `json:"status"`
	Founder         enum.Founder    `json:"founder"`
	CreatedAt       string          `json:"created_at"`
}
