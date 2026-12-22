package user

import (
	"net/http"

	logicuser "github.com/mzjianlu/go-backstage-template/internal/logic/user"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/user"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// BulkDeleteUserHandler 批量删除用户。
func BulkDeleteUserHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var deleteReq user.UserBulkDeleteRequest
		if err := httpx.ParsePost(c, &deleteReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicuser.NewBulkDeleteUserLogic(c, svctx)
		if err := l.BulkDeleteUser(&deleteReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess[any](nil))
	}
}
