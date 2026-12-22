package role

import (
	"net/http"

	logicrole "github.com/mzjianlu/go-backstage-template/internal/logic/role"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/role"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// SwitchRoleHandler 切换角色启用状态。
func SwitchRoleHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var switchReq role.RoleSwitchRequest
		if err := httpx.ParsePost(c, &switchReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicrole.NewSwitchRoleLogic(c, svctx)
		if err := l.SwitchRole(&switchReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess[any](nil))
	}
}
