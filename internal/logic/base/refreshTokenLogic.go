package base

import (
	"errors"
	"fmt"

	"github.com/mzjianlu/go-redis/client"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/jwt"
	"github.com/mzjianlu/tangyuan/core/logz"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/base"
	"github.com/mzjianlu/go-backstage-template/internal/types/resp"
)

// RefreshTokenLogic 刷新令牌业务。
type RefreshTokenLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewRefreshTokenLogic 创建刷新令牌逻辑。
func NewRefreshTokenLogic(c httpx.Context, svctx *svc.ServiceContext) *RefreshTokenLogic {
	return &RefreshTokenLogic{c: c, svctx: svctx}
}

// RefreshToken 用当前访问令牌和刷新令牌换发新令牌。
func (l *RefreshTokenLogic) RefreshToken(r *base.RefreshTokenRequest) (*resp.RefreshTokenResponse, error) {
	jwtConf := l.svctx.Config.Jwt
	claims, err := jwt.Parse(jwtConf.Secret, r.Token, jwt.WithoutTime())
	if err != nil {
		logz.Debug("刷新令牌失败：解析访问令牌失败", logz.Err(err))
		return nil, fmt.Errorf("刷新令牌无效")
	}

	id, err := jwt.ParseID(claims)
	if err != nil {
		logz.Debug("刷新令牌失败：解析用户ID失败", logz.Err(err))
		return nil, fmt.Errorf("刷新令牌无效")
	}
	userID, err := id.Int64()
	if err != nil {
		logz.Debug("刷新令牌失败：解析用户ID失败", logz.Err(err))
		return nil, fmt.Errorf("刷新令牌无效")
	}

	ctx := l.c.Request.Context()
	user, err := l.svctx.Dao.User.FindByID(ctx, userID)
	if err != nil {
		logz.Error("刷新令牌失败：查询用户失败", logz.Err(err))
		return nil, fmt.Errorf("刷新令牌失败")
	}
	if user == nil || user.Status != enum.StatusEnabled {
		_ = l.svctx.Cache.DeleteUserToken(ctx, userID)
		return nil, fmt.Errorf("刷新令牌无效")
	}

	accessToken, refreshToken, err := jwt.Sign(jwt.SignParams{
		Secret:        jwtConf.Secret,
		Expire:        jwtConf.ExpireDuration(),
		RefreshExpire: jwtConf.RefreshExpireDuration(),
		Claims: map[string]any{
			"id":    userID,
			"phone": user.Phone,
			"roles": user.Roles,
		},
	})
	if err != nil {
		logz.Error("签发刷新令牌失败", logz.Err(err))
		return nil, fmt.Errorf("刷新令牌失败")
	}
	accessToken, refreshToken, err = l.svctx.Cache.Client.RefreshToken(ctx, r.Token, r.RefreshToken, client.Token{
		Access:        accessToken,
		Refresh:       refreshToken,
		Expire:        jwtConf.ExpireDuration(),
		RefreshExpire: jwtConf.RefreshExpireDuration(),
	}, id.String())
	if err != nil {
		if errors.Is(err, client.ErrRefreshToken) {
			return nil, fmt.Errorf("刷新令牌无效")
		}
		logz.Error("刷新令牌失败", logz.Err(err))
		return nil, fmt.Errorf("刷新令牌失败")
	}

	return &resp.RefreshTokenResponse{
		Token:        accessToken,
		RefreshToken: refreshToken,
	}, nil
}
