package middleware

import (
	"strings"

	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/utils"
)

// CasbinMiddleware 按上下文中的角色校验接口权限。
func CasbinMiddleware(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		if !enforcePermission(svctx, c, path, c.Request.Method) {
			return
		}
		c.Next()
	}
}

func enforcePermission(svctx *svc.ServiceContext, c httpx.Context, path, method string) bool {
	roleCodes := utils.Roles(c)
	for _, role := range roleCodes {
		ok, err := svctx.Permission.Enforce(role, path, method)
		if err != nil {
			logz.Debug("鉴权失败：Casbin 校验出错",
				logz.String("method", method),
				logz.String("path", path),
				logz.String("role", role),
				logz.Err(err),
			)
			abortForbidden(c)
			return false
		}
		if ok {
			return true
		}
	}

	logz.Debug("鉴权失败：无接口访问权限",
		logz.String("method", method),
		logz.String("path", path),
		logz.String("roles", strings.Join(roleCodes, ",")),
	)
	abortForbidden(c)
	return false
}
