package user

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/gokit/validate/ozzorules"
)

// UserBulkDeleteRequest 按主键列表批量删除用户。
type UserBulkDeleteRequest struct {
	IDs []string `json:"ids"`
}

// Validate 校验批量删除用户请求。
func (r UserBulkDeleteRequest) Validate() error {
	if err := validation.Validate(r.IDs, validation.Required.Error("用户列表不能为空")); err != nil {
		return err
	}
	if err := validation.Validate(r.IDs, validation.Each(validation.Required.Error("用户不能为空"))); err != nil {
		return ozzorules.EachError(err)
	}
	return nil
}
