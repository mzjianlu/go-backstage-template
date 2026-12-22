package init

import (
	"net/http"

	logicinit "github.com/mzjianlu/go-backstage-template/internal/logic/init"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	initreq "github.com/mzjianlu/go-backstage-template/internal/types/req/init"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// CreateInitHandler 提交初始化表单，创建创始人。
func CreateInitHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var req initreq.CreateRequest
		if err := httpx.ParsePost(c, &req); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		founder, err := logicinit.NewCreateInitLogic(c, svctx).CreateInit(&req)
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess(founder))
	}
}
