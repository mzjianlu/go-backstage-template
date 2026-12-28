package loginLog

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// LoginLogPageQuery 登录日志分页查询条件。范围由当前用户决定，不接收额外筛选。
type LoginLogPageQuery struct{}

// LoginLogPageRequest 登录日志分页请求。
type LoginLogPageRequest httpx.PageRequest[LoginLogPageQuery]

// Offset 计算查询偏移量。
func (r LoginLogPageRequest) Offset() int {
	return (r.Current - 1) * r.Size
}

// Validate 校验登录日志分页请求。
func (r LoginLogPageRequest) Validate() error {
	if err := validation.Validate(r.Current, validation.Required.Error("页码不能为空"), validation.Min(1).Error("页码不能小于1")); err != nil {
		return err
	}
	return validation.Validate(r.Size, validation.Required.Error("每页条数不能为空"), validation.Min(1).Error("每页条数不能小于1"), validation.Max(100).Error("每页条数不能超过100"))
}
