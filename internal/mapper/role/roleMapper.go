package role

import (
	"github.com/mzjianlu/go-backstage-template/internal/dto"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/gokit/convert/timeconv"
	"github.com/mzjianlu/gokit/convert/typeconv"
)

// RoleConverDto 将角色 model 与菜单列表转为 RoleDto；r 为 nil 时返回零值。
func RoleConverDto(r *model.Role, menus []dto.MenuDto) dto.RoleDto {
	if r == nil {
		return dto.RoleDto{}
	}
	if menus == nil {
		menus = []dto.MenuDto{}
	}
	return dto.RoleDto{
		ID:          typeconv.FormatInt64(r.ID),
		Name:        r.Name,
		Code:        r.Code,
		Description: r.Description,
		Menus:       menus,
		Status:      r.Status,
		CreatedAt:   timeconv.FormatDateTime(r.CreatedAt),
	}
}
