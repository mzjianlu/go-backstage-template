package role

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/tangyuan/core/httpx"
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
	if err := validation.Validate(r.Current, validation.Required.Error("页码不能为空"), validation.Min(1).Error("页码不能小于1")); err != nil {
		return err
	}
	if err := validation.Validate(r.Size, validation.Required.Error("每页条数不能为空"), validation.Min(1).Error("每页条数不能小于1"), validation.Max(100).Error("每页条数不能超过100")); err != nil {
		return err
	}
	if r.Input == nil {
		return nil
	}
	return validation.Validate(r.Input.Status, validation.In(enum.StatusDisabled, enum.StatusEnabled).Error("状态不合法"))
}
