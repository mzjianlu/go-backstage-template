package base

import (
	"net/http"

	logicbase "github.com/mzjianlu/go-backstage-template/internal/logic/base"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/base"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// RefreshTokenHandler 刷新访问令牌（白名单）。
func RefreshTokenHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var refreshTokenReq base.RefreshTokenRequest
		if err := httpx.ParsePost(c, &refreshTokenReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicbase.NewRefreshTokenLogic(c, svctx)
		refreshTokenResp, err := l.RefreshToken(&refreshTokenReq)
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess(refreshTokenResp))
	}
}
