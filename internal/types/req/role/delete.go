package role

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/gokit/validate/ozzorules"
)

// RoleDeleteRequest 按主键删除单个角色。
type RoleDeleteRequest struct {
	ID string `json:"id"`
}

// Validate 校验删除角色请求。
func (r RoleDeleteRequest) Validate() error {
	return validation.Validate(r.ID, validation.Required.Error("角色不能为空"), ozzorules.SnowflakeID)
}
