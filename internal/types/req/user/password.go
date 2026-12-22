package user

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/gokit/validate/ozzorules"
)

// UserPasswordRequest 修改当前用户密码。
type UserPasswordRequest struct {
	OldPassword     string `json:"old_password"`
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"confirm_password"`
}

// Validate 校验修改密码请求。
func (r UserPasswordRequest) Validate() error {
	if err := validation.Validate(r.OldPassword, validation.Required.Error("旧密码不能为空"), validation.Length(1, 64).Error("旧密码不能超过64个字符")); err != nil {
		return err
	}
	if err := validation.Validate(r.NewPassword, validation.Required.Error("新密码不能为空"), validation.Length(1, 64).Error("新密码不能超过64个字符")); err != nil {
		return err
	}
	return validation.Validate(r.ConfirmPassword, validation.Required.Error("确认密码不能为空"), ozzorules.Equal(r.NewPassword).Error("两次输入的密码不一致"))
}
