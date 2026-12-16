package user

import (
	"net/http"

	"github.com/mzjianlu/tangyuan/core/httpx"
	logicuser "github.com/mzjianlu/go-backstage-template/internal/logic/user"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/user"
)

// DeleteUserHandler 删除单个用户。
func DeleteUserHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var deleteReq user.UserDeleteRequest
		if err := httpx.ParsePost(c, &deleteReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicuser.NewDeleteUserLogic(c, svctx)
		if err := l.DeleteUser(&deleteReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.Success[any]("成功", nil))
	}
}
