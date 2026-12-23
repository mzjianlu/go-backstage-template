package user

import (
	"strconv"

	userDto "github.com/mzjianlu/go-backstage-template/internal/dto/user"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/gokit/convert/timeconv"
)

// UserConverDto 将用户 model、角色编码、角色 ID、可见菜单与权限编码转为 UserDto；u 为 nil 时返回零值。
func UserConverDto(u *model.User, roleCodes, roleIDs []string, menus []userDto.UserMenuDto, permissionCodes []string) userDto.UserDto {
	if u == nil {
		return userDto.UserDto{}
	}
	if roleCodes == nil {
		roleCodes = []string{}
	}
	if roleIDs == nil {
		roleIDs = []string{}
	}
	if menus == nil {
		menus = []userDto.UserMenuDto{}
	}
	if permissionCodes == nil {
		permissionCodes = []string{}
	}
	return userDto.UserDto{
		ID:              strconv.FormatInt(u.ID, 10),
		Nickname:        u.Nickname,
		Phone:           u.Phone,
		Extra:           u.Extra,
		Roles:           roleCodes,
		RoleIDs:         roleIDs,
		Menus:           menus,
		PermissionCodes: permissionCodes,
		Status:          u.Status,
		Founder:         u.Founder,
		CreatedAt:       timeconv.FormatDateTime(u.CreatedAt),
	}
}

// UserMenuConverDto 将菜单 model 转为用户可见菜单；m 为 nil 时返回零值。
func UserMenuConverDto(m *model.Menu) userDto.UserMenuDto {
	if m == nil {
		return userDto.UserMenuDto{}
	}
	return userDto.UserMenuDto{
		Name: m.Name,
		Type: m.Type,
		Path: m.Path,
		Sort: m.Sort,
	}
}

// UserMenusFromModels 将去重后的扁平菜单转为用户可见列表。入参宜已按 sort 升序。
func UserMenusFromModels(menus []*model.Menu) []userDto.UserMenuDto {
	out := make([]userDto.UserMenuDto, 0, len(menus))
	for _, m := range menus {
		if m == nil {
			continue
		}
		out = append(out, UserMenuConverDto(m))
	}
	return out
}
