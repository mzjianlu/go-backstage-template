package user

import (
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
)

// UserDeleteRequest 按主键删除单个用户。
type UserDeleteRequest struct {
	ID string `json:"id"`
}

// Validate 校验删除用户请求。
func (r UserDeleteRequest) Validate() error {
	return validate.Validate(r.ID, rules.Required("用户不能为空"), rules.SnowflakeID)
}
