package role

import (
	"net/http"

	"github.com/mzjianlu/tangyuan/core/httpx"
	logicrole "github.com/mzjianlu/go-backstage-template/internal/logic/role"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/role"
)

// GetRolePageHandler 获取角色分页。
func GetRolePageHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var pageReq role.RolePageRequest
		if err := httpx.ParsePost(c, &pageReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicrole.NewGetRolePageLogic(c, svctx)
		page, err := l.GetRolePage(&pageReq)
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.SuccessPage("成功", page))
	}
}
