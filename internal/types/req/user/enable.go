package user

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// UserEnableRequest 启用用户。
type UserEnableRequest struct {
	ID string `json:"id"`
}

// Validate 校验启用用户请求。
func (r UserEnableRequest) Validate() error {
	return validation.Validate(r.ID, validation.Required.Error("用户不能为空"))
}
