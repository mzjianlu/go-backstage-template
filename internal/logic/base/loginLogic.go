package base

import (
	"fmt"

	"github.com/mzjianlu/go-redis/client"
	"github.com/mzjianlu/gokit/convert/typeconv"
	"github.com/mzjianlu/gokit/crypto/argon2"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/jwt"
	"github.com/mzjianlu/tangyuan/core/logz"
	"github.com/mzjianlu/go-backstage-template/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/base"
	"github.com/mzjianlu/go-backstage-template/internal/types/resp"
)

// LoginLogic 登录业务。
type LoginLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewLoginLogic 创建登录逻辑。
func NewLoginLogic(c httpx.Context, svctx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{c: c, svctx: svctx}
}

// Login 使用手机号 + 密码登录，返回访问令牌与用户信息。
func (l *LoginLogic) Login(r *base.LoginRequest) (*resp.LoginResponse, error) {
	ctx := l.c.Request.Context()

	u, err := l.svctx.Dao.User.FindByPhone(ctx, r.Phone)
	if err != nil {
		logz.Error("查询登录用户失败", logz.Err(err))
		return nil, fmt.Errorf("登录失败")
	}
	if u == nil {
		return nil, fmt.Errorf("手机号或密码错误")
	}
	if u.Status != enum.StatusEnabled {
		return nil, fmt.Errorf("账号已禁用")
	}

	ok, err := argon2.Verify(r.Password, u.Password)
	if err != nil {
		logz.Error("校验密码失败", logz.Err(err))
		return nil, fmt.Errorf("登录失败")
	}
	if !ok {
		return nil, fmt.Errorf("手机号或密码错误")
	}

	userDto, err := l.svctx.Dao.User.FindByID(ctx, u.ID)
	if err != nil {
		logz.Error("查询用户详情失败", logz.Err(err))
		return nil, fmt.Errorf("登录失败")
	}
	if userDto == nil {
		return nil, fmt.Errorf("登录失败")
	}

	jwtConf := l.svctx.Config.Jwt
	accessToken, refreshToken, err := jwt.Sign(jwt.SignParams{
		Secret:        jwtConf.Secret,
		Expire:        jwtConf.ExpireDuration(),
		RefreshExpire: jwtConf.RefreshExpireDuration(),
		Claims: map[string]any{
			"id":    u.ID,
			"phone": u.Phone,
			"roles": userDto.Roles,
		},
	})
	if err != nil {
		logz.Error("签发令牌失败", logz.Err(err))
		return nil, fmt.Errorf("登录失败")
	}
	err = l.svctx.Cache.Client.SaveToken(ctx, client.Token{
		Access:        accessToken,
		Refresh:       refreshToken,
		Expire:        jwtConf.ExpireDuration(),
		RefreshExpire: jwtConf.RefreshExpireDuration(),
	}, typeconv.FormatInt64(u.ID))
	if err != nil {
		logz.Error("保存令牌失败", logz.Err(err))
		return nil, fmt.Errorf("登录失败")
	}

	return &resp.LoginResponse{
		Token:        accessToken,
		RefreshToken: refreshToken,
		User:         userDto,
	}, nil
}
