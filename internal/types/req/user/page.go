package user

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/gokit/validate/ozzorules"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// UserPageQuery 用户分页查询条件。
type UserPageQuery struct {
	Nickname string       `json:"nickname"`
	Phone    string       `json:"phone"`
	Roles    []string     `json:"roles"`
	Status   *enum.Status `json:"status"`
}

// UserPageRequest 用户分页请求。
type UserPageRequest httpx.PageRequest[UserPageQuery]

// Offset 计算查询偏移量。
func (r UserPageRequest) Offset() int {
	return (r.Current - 1) * r.Size
}

// Validate 校验用户分页请求。
func (r UserPageRequest) Validate() error {
	if err := validation.Validate(r.Current, validation.Required.Error("页码不能为空"), validation.Min(1).Error("页码不能小于1")); err != nil {
		return err
	}
	if err := validation.Validate(r.Size, validation.Required.Error("每页条数不能为空"), validation.Min(1).Error("每页条数不能小于1"), validation.Max(100).Error("每页条数不能超过100")); err != nil {
		return err
	}
	if r.Input == nil {
		return nil
	}
	if err := validation.Validate(r.Input.Status, validation.In(enum.StatusDisabled, enum.StatusEnabled).Error("状态不合法")); err != nil {
		return err
	}
	for _, id := range r.Input.Roles {
		if err := validation.Validate(id, validation.Required.Error("角色不能为空"), ozzorules.SnowflakeID); err != nil {
			return err
		}
	}
	return nil
}
