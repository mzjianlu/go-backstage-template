package user

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/gokit/validate/ozzorules"
)

// UserDeleteRequest 按主键删除单个用户。
type UserDeleteRequest struct {
	ID string `json:"id"`
}

// Validate 校验删除用户请求。
func (r UserDeleteRequest) Validate() error {
	return validation.Validate(r.ID, validation.Required.Error("用户不能为空"), ozzorules.SnowflakeID)
}
