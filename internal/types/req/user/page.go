package user

import (
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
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
	if err := validate.Validate(r.Current, rules.Required("页码不能为空"), rules.Min(1, "页码不能小于1")); err != nil {
		return err
	}
	if err := validate.Validate(r.Size, rules.Required("每页条数不能为空"), rules.Min(1, "每页条数不能小于1"), rules.Max(100, "每页条数不能超过100")); err != nil {
		return err
	}
	if r.Input == nil {
		return nil
	}
	if err := validate.Validate(r.Input.Status, rules.In("状态不合法", enum.StatusDisabled, enum.StatusEnabled)); err != nil {
		return err
	}
	return validate.Validate(r.Input.Roles, rules.Each(rules.SnowflakeID))
}
