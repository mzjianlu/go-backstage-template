package role

import (
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
)

// RoleBulkDeleteRequest 按主键列表批量删除角色。
type RoleBulkDeleteRequest struct {
	IDs []string `json:"ids"`
}

// Validate 校验批量删除角色请求。
func (r RoleBulkDeleteRequest) Validate() error {
	return validate.Validate(r.IDs, rules.Required("角色不能为空"), rules.Each(rules.SnowflakeID))
}
