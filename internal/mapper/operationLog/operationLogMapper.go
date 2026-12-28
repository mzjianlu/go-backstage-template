package operationLog

import (
	"strconv"

	operationLogDto "github.com/mzjianlu/go-backstage-template/internal/dto/operationLog"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/gokit/convert/timeconv"
)

// OperationLogConverDto 将操作日志 model 转为 OperationLogDto；row 为 nil 时返回零值。
func OperationLogConverDto(row *model.OperationLog) operationLogDto.OperationLogDto {
	if row == nil {
		return operationLogDto.OperationLogDto{}
	}
	return operationLogDto.OperationLogDto{
		ID:         strconv.FormatInt(row.ID, 10),
		OperatorID: strconv.FormatInt(row.OperatorID, 10),
		Nickname:   row.Nickname,
		Module:     row.Module,
		IP:         row.IP,
		Location:   row.Location,
		Status:     row.Status,
		CreatedAt:  timeconv.FormatDateTime(row.CreatedAt),
	}
}
