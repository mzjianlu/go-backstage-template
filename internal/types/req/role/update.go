package role

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/gokit/validate/ozzorules"
)

// RoleUpdateRequest 更新角色名称和描述。
type RoleUpdateRequest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Validate 校验更新角色请求。
func (r RoleUpdateRequest) Validate() error {
	if err := validation.Validate(r.ID, validation.Required.Error("角色不能为空"), ozzorules.SnowflakeID); err != nil {
		return err
	}
	if err := validation.Validate(r.Name, validation.Required.Error("角色名称不能为空"), validation.Length(1, 64).Error("角色名称不能超过64个字符")); err != nil {
		return err
	}
	return validation.Validate(r.Description, validation.Length(0, 255).Error("角色描述不能超过255个字符"))
}
