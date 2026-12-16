package user

import (
	"errors"
	"net/http"

	"github.com/mzjianlu/tangyuan/core/httpx"
	logicuser "github.com/mzjianlu/go-backstage-template/internal/logic/user"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/user"
)

// UpdatePasswordHandler 修改当前用户密码。
func UpdatePasswordHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var passwordReq user.UserPasswordRequest
		if err := httpx.ParsePost(c, &passwordReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicuser.NewUpdatePasswordLogic(c, svctx)
		if err := l.UpdatePassword(&passwordReq); err != nil {
			if errors.Is(err, logicuser.ErrCurrentUserGone) {
				c.String(http.StatusUnauthorized, httpx.UnauthorizedMessage)
				c.Abort()
				return
			}
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.Success[any]("成功", nil))
	}
}
