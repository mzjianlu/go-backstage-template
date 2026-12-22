package base

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// RefreshTokenRequest 刷新令牌请求。Token 为当前访问令牌，即使已过期也用于识别用户。
type RefreshTokenRequest struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

// Validate 校验刷新令牌请求。
func (r RefreshTokenRequest) Validate() error {
	if err := validation.Validate(r.Token, validation.Required.Error("访问令牌不能为空")); err != nil {
		return err
	}
	return validation.Validate(r.RefreshToken, validation.Required.Error("刷新令牌不能为空"))
}
