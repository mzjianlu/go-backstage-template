package role

import (
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
)

// RoleSwitchRequest 切换角色启用状态。
type RoleSwitchRequest struct {
	ID     string      `json:"id"`
	Status enum.Status `json:"status"`
}

// Validate 校验切换角色状态请求。
func (r RoleSwitchRequest) Validate() error {
	if err := validate.Validate(r.ID, rules.Required("角色不能为空"), rules.SnowflakeID); err != nil {
		return err
	}
	return validate.Validate(r.Status, rules.In("状态不合法", enum.StatusDisabled, enum.StatusEnabled))
}
