package base

import (
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
)

// LoginRequest 登录请求：仅支持手机号。
type LoginRequest struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

// Validate 校验登录请求。
func (r LoginRequest) Validate() error {
	if err := validate.Validate(r.Phone, rules.Required("手机号不能为空")); err != nil {
		return err
	}
	return validate.Validate(r.Password, rules.Required("密码不能为空"))
}
