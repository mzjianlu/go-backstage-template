package user

import (
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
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
	if err := validate.Validate(r.ID, rules.Required("用户不能为空"), rules.SnowflakeID); err != nil {
		return err
	}
	if err := validate.Validate(r.Nickname, rules.Required("昵称不能为空"), rules.RuneLength(2, 5, "昵称需要2到5个字符")); err != nil {
		return err
	}
	if err := validate.Validate(r.Phone, rules.Required("手机号不能为空"), rules.ChineseMobile); err != nil {
		return err
	}
	return validate.Validate(r.Roles, rules.Each(rules.SnowflakeID))
}
