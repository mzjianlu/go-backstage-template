package base

import (
	"net/http"

	"github.com/mzjianlu/tangyuan/core/httpx"
	logicbase "github.com/mzjianlu/go-backstage-template/internal/logic/base"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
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
		c.JSON(http.StatusOK, httpx.Success("成功", &tree))
	}
}
