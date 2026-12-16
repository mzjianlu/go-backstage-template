package user

import (
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
)

// UserBulkDeleteRequest 按主键列表批量删除用户。
type UserBulkDeleteRequest struct {
	IDs []string `json:"ids"`
}

// Validate 校验批量删除用户请求。
func (r UserBulkDeleteRequest) Validate() error {
	return validate.Validate(r.IDs, rules.Required("用户不能为空"), rules.Each(rules.SnowflakeID))
}
