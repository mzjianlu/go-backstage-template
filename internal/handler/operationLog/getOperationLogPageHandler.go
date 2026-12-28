package operationLog

import (
	"net/http"

	logicoperationLog "github.com/mzjianlu/go-backstage-template/internal/logic/operationLog"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/operationLog"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// GetOperationLogPageHandler 获取操作日志分页。
func GetOperationLogPageHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var pageReq operationLog.OperationLogPageRequest
		if err := httpx.ParsePost(c, &pageReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicoperationLog.NewGetOperationLogPageLogic(c, svctx)
		page, err := l.GetOperationLogPage(&pageReq)
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccessPage(page))
	}
}
