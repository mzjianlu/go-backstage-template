package base

import (
	"errors"
	"fmt"

	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/utils"
)

// ErrLogoutUserGone 当前登录用户无效，无法退出。
var ErrLogoutUserGone = errors.New("当前用户无效")

// LogoutLogic 退出登录业务。
type LogoutLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewLogoutLogic 创建退出登录逻辑。
func NewLogoutLogic(c httpx.Context, svctx *svc.ServiceContext) *LogoutLogic {
	return &LogoutLogic{c: c, svctx: svctx}
}

// Logout 删除当前用户的访问令牌和刷新令牌。
func (l *LogoutLogic) Logout() error {
	id := utils.UserID(l.c)
	if id == "" {
		return ErrLogoutUserGone
	}
	if err := l.svctx.Cache.Client.DeleteToken(l.c.Request.Context(), id); err != nil {
		logz.Error("退出登录失败", logz.Err(err))
		return fmt.Errorf("退出失败")
	}
	return nil
}
