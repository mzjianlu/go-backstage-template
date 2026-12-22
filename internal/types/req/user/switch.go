package user

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/gokit/validate/ozzorules"
)

// UserSwitchRequest 切换用户启用状态。
type UserSwitchRequest struct {
	ID     string      `json:"id"`
	Status enum.Status `json:"status"`
}

// Validate 校验切换用户状态请求。
func (r UserSwitchRequest) Validate() error {
	if err := validation.Validate(r.ID, validation.Required.Error("用户不能为空"), ozzorules.SnowflakeID); err != nil {
		return err
	}
	return validation.Validate(r.Status, validation.In(enum.StatusDisabled, enum.StatusEnabled).Error("状态不合法"))
}
