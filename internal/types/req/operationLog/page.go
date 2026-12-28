package operationLog

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// OperationLogPageQuery 操作日志分页查询条件。范围由当前用户决定，不接收额外筛选。
type OperationLogPageQuery struct{}

// OperationLogPageRequest 操作日志分页请求。
type OperationLogPageRequest httpx.PageRequest[OperationLogPageQuery]

// Offset 计算查询偏移量。
func (r OperationLogPageRequest) Offset() int {
	return (r.Current - 1) * r.Size
}

// Validate 校验操作日志分页请求。
func (r OperationLogPageRequest) Validate() error {
	if err := validation.Validate(r.Current, validation.Required.Error("页码不能为空"), validation.Min(1).Error("页码不能小于1")); err != nil {
		return err
	}
	return validation.Validate(r.Size, validation.Required.Error("每页条数不能为空"), validation.Min(1).Error("每页条数不能小于1"), validation.Max(100).Error("每页条数不能超过100"))
}
