package role

import (
	"net/http"

	"github.com/mzjianlu/tangyuan/core/httpx"
	logicrole "github.com/mzjianlu/go-backstage-template/internal/logic/role"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/role"
)

// CreateRoleHandler 创建角色。
func CreateRoleHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var createReq role.RoleCreateRequest
		if err := httpx.ParsePost(c, &createReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicrole.NewCreateRoleLogic(c, svctx)
		created, err := l.CreateRole(&createReq)
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.Success("成功", created))
	}
}
