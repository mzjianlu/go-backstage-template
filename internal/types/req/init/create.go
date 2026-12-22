package initreq

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/gokit/validate/ozzorules"
)

// CreateRequest 初始化创建创始人。密码使用默认初始密码，请求不传。
type CreateRequest struct {
	Phone    string `json:"phone"`
	Nickname string `json:"nickname"`
}

// Validate 校验创始人表单。
func (r CreateRequest) Validate() error {
	if err := validation.Validate(r.Phone, validation.Required.Error("手机号不能为空"), ozzorules.ChineseMobile); err != nil {
		return err
	}
	return validation.Validate(r.Nickname, validation.Required.Error("昵称不能为空"), validation.RuneLength(2, 5).Error("昵称需要2到5个字符"))
}
