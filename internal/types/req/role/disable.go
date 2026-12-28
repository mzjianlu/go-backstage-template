package role

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// RoleDisableRequest 禁用角色。
type RoleDisableRequest struct {
	ID string `json:"id"`
}

// Validate 校验禁用角色请求。
func (r RoleDisableRequest) Validate() error {
	return validation.Validate(r.ID, validation.Required.Error("角色不能为空"))
}
