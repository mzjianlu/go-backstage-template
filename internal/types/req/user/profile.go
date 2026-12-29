package user

import (
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/go-backstage-template/internal/common/types"
	"github.com/mzjianlu/gokit/validate/ozzorules"
)

var avatarPath = regexp.MustCompile(`^/file/[0-9a-f]{32}\.[A-Za-z0-9]{1,16}$`)

// UserProfileRequest 更新当前用户昵称、手机号和头像。
type UserProfileRequest struct {
	Nickname string          `json:"nickname"`
	Phone    string          `json:"phone"`
	Extra    types.UserExtra `json:"extra"`
}

// Validate 校验更新当前用户资料请求。
func (r UserProfileRequest) Validate() error {
	if err := validation.Validate(r.Nickname, validation.Required.Error("昵称不能为空"), validation.RuneLength(2, 5).Error("昵称需要2到5个字符")); err != nil {
		return err
	}
	if err := validation.Validate(r.Phone, validation.Required.Error("手机号不能为空"), ozzorules.ChineseMobile); err != nil {
		return err
	}
	if r.Extra.Avatar == "" {
		return nil
	}
	return validation.Validate(r.Extra.Avatar, validation.Match(avatarPath).Error("头像地址不合法"))
}
