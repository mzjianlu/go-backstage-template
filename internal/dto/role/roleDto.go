package role

import (
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	menuDto "github.com/mzjianlu/go-backstage-template/internal/dto/menu"
)

// RoleDto 角色对外传输对象。
type RoleDto struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Code        string            `json:"code"`
	Description string            `json:"description"`
	Menus       []menuDto.MenuDto `json:"menus"`
	Status      enum.Status       `json:"status"`
	Builtin     enum.Founder      `json:"builtin"`
	CreatedAt   string            `json:"created_at"`
}
