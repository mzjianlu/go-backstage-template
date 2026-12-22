package user

import (
	"net/http"

	logicuser "github.com/mzjianlu/go-backstage-template/internal/logic/user"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/user"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// UpdateUserHandler 更新用户。
func UpdateUserHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var updateReq user.UserUpdateRequest
		if err := httpx.ParsePost(c, &updateReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicuser.NewUpdateUserLogic(c, svctx)
		updated, err := l.UpdateUser(&updateReq)
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess(updated))
	}
}
