package user

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/gokit/validate/ozzorules"
)

// UserCreateRequest 创建用户。
type UserCreateRequest struct {
	Phone    string   `json:"phone"`
	Nickname string   `json:"nickname"`
	Roles    []string `json:"roles"`
}

// Validate 校验创建用户请求。
func (r UserCreateRequest) Validate() error {
	if err := validation.Validate(r.Phone, validation.Required.Error("手机号不能为空"), ozzorules.ChineseMobile); err != nil {
		return err
	}
	if err := validation.Validate(r.Nickname, validation.Required.Error("昵称不能为空"), validation.RuneLength(2, 5).Error("昵称需要2到5个字符")); err != nil {
		return err
	}
	for _, id := range r.Roles {
		if err := validation.Validate(id, validation.Required.Error("角色不能为空"), ozzorules.SnowflakeID); err != nil {
			return err
		}
	}
	return nil
}
