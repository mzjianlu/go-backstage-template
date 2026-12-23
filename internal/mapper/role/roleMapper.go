package role

import (
	"strconv"

	menuDto "github.com/mzjianlu/go-backstage-template/internal/dto/menu"
	roleDto "github.com/mzjianlu/go-backstage-template/internal/dto/role"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/gokit/convert/timeconv"
)

// RoleConverDto 将角色 model 与菜单列表转为 RoleDto；r 为 nil 时返回零值。
func RoleConverDto(r *model.Role, menus []menuDto.MenuDto) roleDto.RoleDto {
	if r == nil {
		return roleDto.RoleDto{}
	}
	if menus == nil {
		menus = []menuDto.MenuDto{}
	}
	return roleDto.RoleDto{
		ID:          strconv.FormatInt(r.ID, 10),
		Name:        r.Name,
		Code:        r.Code,
		Description: r.Description,
		Menus:       menus,
		Status:      r.Status,
		Builtin:     r.Builtin,
		CreatedAt:   timeconv.FormatDateTime(r.CreatedAt),
	}
}
