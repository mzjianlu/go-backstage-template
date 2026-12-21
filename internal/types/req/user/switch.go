package user

import (
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
)

// UserSwitchRequest 切换用户启用状态。
type UserSwitchRequest struct {
	ID     string      `json:"id"`
	Status enum.Status `json:"status"`
}

// Validate 校验切换用户状态请求。
func (r UserSwitchRequest) Validate() error {
	if err := validate.Validate(r.ID, rules.Required("用户不能为空"), rules.SnowflakeID); err != nil {
		return err
	}
	return validate.Validate(r.Status, rules.In("状态不合法", enum.StatusDisabled, enum.StatusEnabled))
}
