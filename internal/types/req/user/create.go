package user

import (
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
)

// UserCreateRequest 创建用户。
type UserCreateRequest struct {
	Phone    string   `json:"phone"`
	Nickname string   `json:"nickname"`
	Roles    []string `json:"roles"`
}

// Validate 校验创建用户请求。
func (r UserCreateRequest) Validate() error {
	if err := validate.Validate(r.Phone, rules.Required("手机号不能为空"), rules.ChineseMobile); err != nil {
		return err
	}
	if err := validate.Validate(r.Nickname, rules.Required("昵称不能为空"), rules.RuneLength(2, 5, "昵称需要2到5个字符")); err != nil {
		return err
	}
	return validate.Validate(r.Roles, rules.Each(rules.SnowflakeID))
}
