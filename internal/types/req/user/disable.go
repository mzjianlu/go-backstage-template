package user

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// UserDisableRequest 禁用用户。
type UserDisableRequest struct {
	ID string `json:"id"`
}

// Validate 校验禁用用户请求。
func (r UserDisableRequest) Validate() error {
	return validation.Validate(r.ID, validation.Required.Error("用户不能为空"))
}
