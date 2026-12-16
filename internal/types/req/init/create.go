package initreq

import (
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
)

// CreateRequest 初始化创建创始人。密码使用默认初始密码，请求不传。
type CreateRequest struct {
	Phone    string `json:"phone"`
	Nickname string `json:"nickname"`
}

// Validate 校验创始人表单。
func (r CreateRequest) Validate() error {
	if err := validate.Validate(r.Phone, rules.Required("手机号不能为空"), rules.ChineseMobile); err != nil {
		return err
	}
	return validate.Validate(r.Nickname, rules.Required("昵称不能为空"), rules.RuneLength(2, 5, "昵称需要2到5个字符"))
}
