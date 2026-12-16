package middleware

import (
	"net/http"
	"strings"

	"github.com/mzjianlu/go-redis/client"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/jwt"
	"github.com/mzjianlu/tangyuan/core/logz"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/utils"
)

const bearerPrefix = "Bearer "

// JwtMiddleware 校验访问令牌，通过后将用户信息写入上下文。
func JwtMiddleware(svctx *svc.ServiceContext) httpx.HandlerFunc {
	secret := svctx.Config.Jwt.Secret

	return func(c httpx.Context) {
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		method := c.Request.Method
		if !authenticateToken(c, svctx.Cache.Client, secret, path, method) {
			return
		}
		c.Next()
	}
}

// authenticateToken 解析并校验访问令牌，通过后将用户信息写入上下文。
func authenticateToken(c httpx.Context, rdb *client.Cache, secret, path, method string) bool {
	accessToken := extractBearerToken(c.GetHeader("Authorization"))
	if accessToken == "" {
		logz.Debug("鉴权失败：缺少访问令牌",
			logz.String("method", method),
			logz.String("path", path),
		)
		abortUnauthorized(c)
		return false
	}

	claims, err := jwt.Parse(secret, accessToken)
	if err != nil {
		logz.Debug("鉴权失败：解析令牌失败",
			logz.String("method", method),
			logz.String("path", path),
			logz.Err(err),
		)
		abortUnauthorized(c)
		return false
	}

	userID, err := jwt.ParseID(claims)
	if err != nil {
		logz.Debug("鉴权失败：解析用户ID失败",
			logz.String("method", method),
			logz.String("path", path),
			logz.Err(err),
		)
		abortUnauthorized(c)
		return false
	}
	match, err := rdb.CompareToken(c.Request.Context(), accessToken, userID.String())
	if err != nil {
		logz.Debug("鉴权失败：比对缓存令牌出错",
			logz.String("method", method),
			logz.String("path", path),
			logz.String("user_id", userID.String()),
			logz.Err(err),
		)
		abortUnauthorized(c)
		return false
	}
	if !match {
		logz.Debug("鉴权失败：访问令牌与缓存不一致",
			logz.String("method", method),
			logz.String("path", path),
			logz.String("user_id", userID.String()),
		)
		abortUnauthorized(c)
		return false
	}

	utils.SetAccessToken(c, accessToken)
	utils.SetUserID(c, userID)
	utils.SetPhone(c, claims["phone"])
	utils.SetRoles(c, claims["roles"])
	return true
}

func abortUnauthorized(c httpx.Context) {
	c.String(http.StatusUnauthorized, httpx.UnauthorizedMessage)
	c.Abort()
}

func abortForbidden(c httpx.Context) {
	c.String(http.StatusForbidden, httpx.ForbiddenMessage)
	c.Abort()
}

func extractBearerToken(authorization string) string {
	if !strings.HasPrefix(authorization, bearerPrefix) {
		return ""
	}
	return authorization[len(bearerPrefix):]
}
