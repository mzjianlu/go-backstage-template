package role

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/gokit/validate/ozzorules"
)

// RoleBulkDeleteRequest 按主键列表批量删除角色。
type RoleBulkDeleteRequest struct {
	IDs []string `json:"ids"`
}

// Validate 校验批量删除角色请求。
func (r RoleBulkDeleteRequest) Validate() error {
	if err := validation.Validate(r.IDs, validation.Required.Error("角色列表不能为空")); err != nil {
		return err
	}
	if err := validation.Validate(r.IDs, validation.Each(validation.Required.Error("角色不能为空"))); err != nil {
		return ozzorules.EachError(err)
	}
	return nil
}
