package base

import (
	"net/http"

	logicbase "github.com/mzjianlu/go-backstage-template/internal/logic/base"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/base"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// LoginHandler 用户登录（手机号）。
func LoginHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var loginReq base.LoginRequest
		if err := httpx.ParsePost(c, &loginReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicbase.NewLoginLogic(c, svctx)
		loginResp, err := l.Login(&loginReq)
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess(loginResp))
	}
}
