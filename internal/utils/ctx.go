package utils

import (
	"encoding/json"

	"github.com/mzjianlu/tangyuan/core/httpx"
)

const (
	accessToken = "access_token"
	userID      = "user_id"
	phone       = "phone"
	roles       = "roles"
)

// SetAccessToken 将访问令牌写入上下文。
func SetAccessToken(c httpx.Context, token string) {
	c.Set(accessToken, token)
}

// AccessToken 从上下文读取访问令牌；不存在或类型不符时返回空字符串。
func AccessToken(c httpx.Context) string {
	v, ok := c.Get(accessToken)
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}

// SetUserID 将用户 ID 写入上下文。
func SetUserID(c httpx.Context, id any) {
	c.Set(userID, id)
}

// UserID 从上下文读取字符串形式的用户 ID；类型不符时返回空字符串。
func UserID(c httpx.Context) string {
	v, ok := c.Get(userID)
	if !ok {
		return ""
	}
	id, ok := v.(json.Number)
	if !ok {
		return ""
	}
	return id.String()
}

// UserIDInt64 从上下文读取 int64 形式的用户 ID；类型不符或解析失败时返回 0。
func UserIDInt64(c httpx.Context) int64 {
	v, ok := c.Get(userID)
	if !ok {
		return 0
	}
	id, ok := v.(json.Number)
	if !ok {
		return 0
	}
	n, err := id.Int64()
	if err != nil {
		return 0
	}
	return n
}

// SetPhone 将手机号写入上下文。
func SetPhone(c httpx.Context, value any) {
	c.Set(phone, value)
}

// Phone 从上下文读取手机号；不存在或类型不符时返回空字符串。
func Phone(c httpx.Context) string {
	v, ok := c.Get(phone)
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}

// SetRoles 将角色列表写入上下文。
func SetRoles(c httpx.Context, list any) {
	c.Set(roles, list)
}

// Roles 从上下文读取角色编码列表；类型不符时返回空切片。
func Roles(c httpx.Context) []string {
	v, ok := c.Get(roles)
	if !ok || v == nil {
		return []string{}
	}
	if list, ok := v.([]string); ok {
		out := make([]string, len(list))
		copy(out, list)
		return out
	}
	list, ok := v.([]any)
	if !ok {
		return []string{}
	}
	out := make([]string, 0, len(list))
	for _, item := range list {
		s, ok := item.(string)
		if !ok {
			continue
		}
		out = append(out, s)
	}
	return out
}
