package role

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/gokit/validate/ozzorules"
)

// RoleMenuRequest 修改角色菜单。
type RoleMenuRequest struct {
	ID      string   `json:"id"`
	MenuIDs []string `json:"menu_ids"`
}

// Validate 校验修改角色菜单请求。
func (r RoleMenuRequest) Validate() error {
	if err := validation.Validate(r.ID, validation.Required.Error("角色不能为空")); err != nil {
		return err
	}
	if err := validation.Validate(r.MenuIDs, validation.Each(validation.Required.Error("菜单不能为空"))); err != nil {
		return ozzorules.EachError(err)
	}
	return nil
}
