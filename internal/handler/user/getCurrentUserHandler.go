package user

import (
	"errors"
	"net/http"

	logicuser "github.com/mzjianlu/go-backstage-template/internal/logic/user"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// GetCurrentUserHandler 获取当前登录用户。
func GetCurrentUserHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		l := logicuser.NewGetCurrentUserLogic(c, svctx)
		u, err := l.GetCurrentUser()
		if err != nil {
			if errors.Is(err, logicuser.ErrCurrentUserGone) {
				c.String(http.StatusUnauthorized, httpx.UnauthorizedMessage)
				c.Abort()
				return
			}
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess(u))
	}
}
