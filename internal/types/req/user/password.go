package user

import (
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
)

// UserPasswordRequest 修改当前用户密码。
type UserPasswordRequest struct {
	OldPassword     string `json:"old_password"`
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"confirm_password"`
}

// Validate 校验修改密码请求。
func (r UserPasswordRequest) Validate() error {
	if err := validate.Validate(r.OldPassword, rules.Required("旧密码不能为空"), rules.Length(1, 64, "旧密码不能超过64个字符")); err != nil {
		return err
	}
	if err := validate.Validate(r.NewPassword, rules.Required("新密码不能为空"), rules.Length(1, 64, "新密码不能超过64个字符")); err != nil {
		return err
	}
	return validate.Validate(r.ConfirmPassword, rules.Required("确认密码不能为空"), func(value any) error {
		confirm, _ := value.(string)
		if confirm != r.NewPassword {
			return validate.NewError("validation_password_confirm", "两次输入的密码不一致")
		}
		return nil
	})
}
