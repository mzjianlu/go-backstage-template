package base

import (
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
)

// RefreshTokenRequest 刷新令牌请求。Token 为当前访问令牌，即使已过期也用于识别用户。
type RefreshTokenRequest struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

// Validate 校验刷新令牌请求。
func (r RefreshTokenRequest) Validate() error {
	if err := validate.Validate(r.Token, rules.Required("访问令牌不能为空")); err != nil {
		return err
	}
	return validate.Validate(r.RefreshToken, rules.Required("刷新令牌不能为空"))
}
