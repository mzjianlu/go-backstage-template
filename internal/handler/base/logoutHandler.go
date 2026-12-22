package base

import (
	"errors"
	"net/http"

	logicbase "github.com/mzjianlu/go-backstage-template/internal/logic/base"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// LogoutHandler 退出登录，删除当前用户令牌。
func LogoutHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		l := logicbase.NewLogoutLogic(c, svctx)
		if err := l.Logout(); err != nil {
			if errors.Is(err, logicbase.ErrLogoutUserGone) {
				c.String(http.StatusUnauthorized, httpx.UnauthorizedMessage)
				c.Abort()
				return
			}
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess[any](nil))
	}
}
