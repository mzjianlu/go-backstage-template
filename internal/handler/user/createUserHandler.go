package user

import (
	"net/http"

	"github.com/mzjianlu/tangyuan/core/httpx"
	logicuser "github.com/mzjianlu/go-backstage-template/internal/logic/user"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/user"
)

// CreateUserHandler 创建用户。
func CreateUserHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var createReq user.UserCreateRequest
		if err := httpx.ParsePost(c, &createReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicuser.NewCreateUserLogic(c, svctx)
		created, err := l.CreateUser(&createReq)
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.Success("成功", created))
	}
}
