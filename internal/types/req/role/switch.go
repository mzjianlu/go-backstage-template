package role

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/gokit/validate/ozzorules"
)

// RoleSwitchRequest 切换角色启用状态。
type RoleSwitchRequest struct {
	ID     string      `json:"id"`
	Status enum.Status `json:"status"`
}

// Validate 校验切换角色状态请求。
func (r RoleSwitchRequest) Validate() error {
	if err := validation.Validate(r.ID, validation.Required.Error("角色不能为空"), ozzorules.SnowflakeID); err != nil {
		return err
	}
	return validation.Validate(r.Status, validation.In(enum.StatusDisabled, enum.StatusEnabled).Error("状态不合法"))
}
