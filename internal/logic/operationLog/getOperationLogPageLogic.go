package operationLog

import (
	"fmt"

	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	operationLogDto "github.com/mzjianlu/go-backstage-template/internal/dto/operationLog"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/operationLog"
	"github.com/mzjianlu/go-backstage-template/internal/utils"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// GetOperationLogPageLogic 获取操作日志分页业务。
type GetOperationLogPageLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewGetOperationLogPageLogic 创建获取操作日志分页逻辑。
func NewGetOperationLogPageLogic(c httpx.Context, svctx *svc.ServiceContext) *GetOperationLogPageLogic {
	return &GetOperationLogPageLogic{c: c, svctx: svctx}
}

// GetOperationLogPage 分页获取操作日志。创始人不限制操作人，其他人只看自己。
func (l *GetOperationLogPageLogic) GetOperationLogPage(pageReq *operationLog.OperationLogPageRequest) (*httpx.Page[operationLogDto.OperationLogDto], error) {
	userID := utils.UserIDInt64(l.c)
	if userID == 0 {
		return nil, fmt.Errorf("当前用户无效")
	}

	ctx := l.c.Request.Context()
	current, err := l.svctx.Dao.User.FindEntityByID(ctx, userID)
	if err != nil {
		logz.Error("查询当前用户失败", logz.Err(err))
		return nil, fmt.Errorf("获取操作日志分页失败")
	}
	if current == nil {
		return nil, fmt.Errorf("当前用户无效")
	}

	queryOperatorID := userID
	if current.Founder == enum.FounderYes {
		queryOperatorID = 0
	}

	items, total, err := l.svctx.Dao.OperationLog.Page(ctx, queryOperatorID, pageReq)
	if err != nil {
		logz.Error("查询操作日志分页失败", logz.Err(err))
		return nil, fmt.Errorf("获取操作日志分页失败")
	}

	records := make([]*operationLogDto.OperationLogDto, 0, len(items))
	for i := range items {
		records = append(records, &items[i])
	}

	return &httpx.Page[operationLogDto.OperationLogDto]{
		Current: pageReq.Current,
		Size:    pageReq.Size,
		Total:   total,
		Records: records,
		HasMore: pageReq.Current*pageReq.Size < total,
	}, nil
}
