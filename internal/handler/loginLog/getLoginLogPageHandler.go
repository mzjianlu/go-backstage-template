package loginLog

import (
	"net/http"

	logicloginLog "github.com/mzjianlu/go-backstage-template/internal/logic/loginLog"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/loginLog"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// GetLoginLogPageHandler 获取登录日志分页。
func GetLoginLogPageHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var pageReq loginLog.LoginLogPageRequest
		if err := httpx.ParsePost(c, &pageReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicloginLog.NewGetLoginLogPageLogic(c, svctx)
		page, err := l.GetLoginLogPage(&pageReq)
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccessPage(page))
	}
}
