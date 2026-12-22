package base

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// LoginRequest 登录请求：仅支持手机号。
type LoginRequest struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

// Validate 校验登录请求。
func (r LoginRequest) Validate() error {
	if err := validation.Validate(r.Phone, validation.Required.Error("手机号不能为空")); err != nil {
		return err
	}
	return validation.Validate(r.Password, validation.Required.Error("密码不能为空"))
}
