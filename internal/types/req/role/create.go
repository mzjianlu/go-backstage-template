package role

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

// RoleCreateRequest 创建角色。
type RoleCreateRequest struct {
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

// Validate 校验创建角色请求。
func (r RoleCreateRequest) Validate() error {
	if err := validation.Validate(r.Name, validation.Required.Error("角色名称不能为空"), validation.Length(1, 64).Error("角色名称不能超过64个字符")); err != nil {
		return err
	}
	if err := validation.Validate(r.Code, validation.Required.Error("角色编码不能为空"), validation.Length(1, 64).Error("角色编码不能超过64个字符"), is.Alpha.Error("角色编码必须是英文")); err != nil {
		return err
	}
	return validation.Validate(r.Description, validation.Length(0, 255).Error("角色描述不能超过255个字符"))
}
