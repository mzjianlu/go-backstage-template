package role

import (
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
)

// RoleDeleteRequest 按主键删除单个角色。
type RoleDeleteRequest struct {
	ID string `json:"id"`
}

// Validate 校验删除角色请求。
func (r RoleDeleteRequest) Validate() error {
	return validate.Validate(r.ID, rules.Required("角色不能为空"), rules.SnowflakeID)
}
