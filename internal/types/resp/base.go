package resp

import "github.com/mzjianlu/go-backstage-template/internal/dto"

// LoginResponse 登录响应。
type LoginResponse struct {
	Token        string       `json:"token"`
	RefreshToken string       `json:"refresh_token"`
	User         *dto.UserDto `json:"user"`
}

// RefreshTokenResponse 刷新令牌响应。
type RefreshTokenResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

// Option 选项。Value 的类型由调用方决定。
type Option[T any] struct {
	Value T      `json:"value"`
	Label string `json:"label"`
}
