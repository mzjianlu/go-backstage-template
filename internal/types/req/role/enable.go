package role

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// RoleEnableRequest 启用角色。
type RoleEnableRequest struct {
	ID string `json:"id"`
}

// Validate 校验启用角色请求。
func (r RoleEnableRequest) Validate() error {
	return validation.Validate(r.ID, validation.Required.Error("角色不能为空"))
}
