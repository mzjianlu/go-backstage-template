package base

import (
	"net/http"

	logicbase "github.com/mzjianlu/go-backstage-template/internal/logic/base"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// GetMenuTreeHandler 获取菜单树（白名单）。
func GetMenuTreeHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		l := logicbase.NewGetMenuTreeLogic(c, svctx)
		tree, err := l.GetMenuTree()
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess(&tree))
	}
}
