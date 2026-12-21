package role

import (
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
)

// RolePageQuery 角色分页查询条件。
type RolePageQuery struct {
	Name   string       `json:"name"`
	Code   string       `json:"code"`
	Status *enum.Status `json:"status"`
}

// RolePageRequest 角色分页请求。
type RolePageRequest httpx.PageRequest[RolePageQuery]

// Offset 计算查询偏移量。
func (r RolePageRequest) Offset() int {
	return (r.Current - 1) * r.Size
}

// Validate 校验角色分页请求。
func (r RolePageRequest) Validate() error {
	if err := validate.Validate(r.Current, rules.Required("页码不能为空"), rules.Min(1, "页码不能小于1")); err != nil {
		return err
	}
	if err := validate.Validate(r.Size, rules.Required("每页条数不能为空"), rules.Min(1, "每页条数不能小于1"), rules.Max(100, "每页条数不能超过100")); err != nil {
		return err
	}
	if r.Input == nil {
		return nil
	}
	return validate.Validate(r.Input.Status, rules.In("状态不合法", enum.StatusDisabled, enum.StatusEnabled))
}
