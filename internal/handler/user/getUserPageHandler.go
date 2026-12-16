package user

import (
	"net/http"

	"github.com/mzjianlu/tangyuan/core/httpx"
	logicuser "github.com/mzjianlu/go-backstage-template/internal/logic/user"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/user"
)

// GetUserPageHandler 获取用户分页。
func GetUserPageHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var pageReq user.UserPageRequest
		if err := httpx.ParsePost(c, &pageReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicuser.NewGetUserPageLogic(c, svctx)
		page, err := l.GetUserPage(&pageReq)
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.SuccessPage("成功", page))
	}
}
