package operationLog

import (
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
)

// OperationLogDto 操作日志对外传输对象。
type OperationLogDto struct {
	ID         string       `json:"id"`
	OperatorID string       `json:"operator_id"`
	Nickname   string       `json:"nickname"`
	Module     string       `json:"module"`
	IP         string       `json:"ip"`
	Location   string       `json:"location"`
	Status     enum.Status3 `json:"status"`
	CreatedAt  string       `json:"created_at"`
}
