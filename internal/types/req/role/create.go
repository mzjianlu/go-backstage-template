package role

import (
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
)

// RoleCreateRequest 创建角色。
type RoleCreateRequest struct {
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

// Validate 校验创建角色请求。
func (r RoleCreateRequest) Validate() error {
	if err := validate.Validate(r.Name, rules.Required("角色名称不能为空"), rules.Length(1, 64, "角色名称不能超过64个字符")); err != nil {
		return err
	}
	if err := validate.Validate(r.Code, rules.Required("角色编码不能为空"), rules.Length(1, 64, "角色编码不能超过64个字符")); err != nil {
		return err
	}
	return validate.Validate(r.Description, rules.Length(0, 255, "角色描述不能超过255个字符"))
}
