package user

import (
	"errors"
	"net/http"

	logicuser "github.com/mzjianlu/go-backstage-template/internal/logic/user"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/user"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// UpdateProfileHandler 更新当前用户资料。
func UpdateProfileHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var profileReq user.UserProfileRequest
		if err := httpx.ParsePost(c, &profileReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicuser.NewUpdateProfileLogic(c, svctx)
		updated, err := l.UpdateProfile(&profileReq)
		if err != nil {
			if errors.Is(err, logicuser.ErrCurrentUserGone) {
				c.String(http.StatusUnauthorized, httpx.UnauthorizedMessage)
				c.Abort()
				return
			}
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess(updated))
	}
}
