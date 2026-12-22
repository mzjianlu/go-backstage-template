package user

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/gokit/validate/ozzorules"
)

// UserUpdateRequest 更新用户昵称、手机号和角色。
type UserUpdateRequest struct {
	ID       string   `json:"id"`
	Nickname string   `json:"nickname"`
	Phone    string   `json:"phone"`
	Roles    []string `json:"roles"`
}

// Validate 校验更新用户请求。
func (r UserUpdateRequest) Validate() error {
	if err := validation.Validate(r.ID, validation.Required.Error("用户不能为空"), ozzorules.SnowflakeID); err != nil {
		return err
	}
	if err := validation.Validate(r.Nickname, validation.Required.Error("昵称不能为空"), validation.RuneLength(2, 5).Error("昵称需要2到5个字符")); err != nil {
		return err
	}
	if err := validation.Validate(r.Phone, validation.Required.Error("手机号不能为空"), ozzorules.ChineseMobile); err != nil {
		return err
	}
	for _, id := range r.Roles {
		if err := validation.Validate(id, validation.Required.Error("角色不能为空"), ozzorules.SnowflakeID); err != nil {
			return err
		}
	}
	return nil
}
