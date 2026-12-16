package role

import (
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
)

// RoleMenuRequest 修改角色菜单。
type RoleMenuRequest struct {
	ID      string   `json:"id"`
	MenuIDs []string `json:"menu_ids"`
}

// Validate 校验修改角色菜单请求。
func (r RoleMenuRequest) Validate() error {
	if err := validate.Validate(r.ID, rules.Required("角色不能为空"), rules.SnowflakeID); err != nil {
		return err
	}
	return validate.Validate(r.MenuIDs, rules.Each(rules.SnowflakeID))
}
