package role

import (
	"net/http"

	"github.com/mzjianlu/tangyuan/core/httpx"
	logicrole "github.com/mzjianlu/go-backstage-template/internal/logic/role"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
)

// GetRoleSelectorHandler 获取角色选择器列表。
func GetRoleSelectorHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		l := logicrole.NewGetRoleSelectorLogic(c, svctx)
		items, err := l.GetRoleSelector()
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.Success("成功", &items))
	}
}
