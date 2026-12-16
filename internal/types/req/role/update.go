package role

import (
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
)

// RoleUpdateRequest 更新角色名称和描述。
type RoleUpdateRequest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Validate 校验更新角色请求。
func (r RoleUpdateRequest) Validate() error {
	if err := validate.Validate(r.ID, rules.Required("角色不能为空"), rules.SnowflakeID); err != nil {
		return err
	}
	if err := validate.Validate(r.Name, rules.Required("角色名称不能为空"), rules.Length(1, 64, "角色名称不能超过64个字符")); err != nil {
		return err
	}
	return validate.Validate(r.Description, rules.Length(0, 255, "角色描述不能超过255个字符"))
}
