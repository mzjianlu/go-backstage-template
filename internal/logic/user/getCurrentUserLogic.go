package user

import (
	"errors"
	"fmt"

	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	userDto "github.com/mzjianlu/go-backstage-template/internal/dto/user"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/utils"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

var ErrCurrentUserGone = errors.New("当前用户无效")

// GetCurrentUserLogic 获取当前用户业务。
type GetCurrentUserLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewGetCurrentUserLogic 创建获取当前用户逻辑。
func NewGetCurrentUserLogic(c httpx.Context, svctx *svc.ServiceContext) *GetCurrentUserLogic {
	return &GetCurrentUserLogic{c: c, svctx: svctx}
}

// GetCurrentUser 按令牌中的用户 ID 查询最新用户信息。
func (l *GetCurrentUserLogic) GetCurrentUser() (*userDto.UserDto, error) {
	id := utils.UserIDInt64(l.c)
	if id == 0 {
		return nil, ErrCurrentUserGone
	}

	ctx := l.c.Request.Context()
	u, err := l.svctx.Dao.User.FindByID(ctx, id)
	if err != nil {
		logz.Error("查询当前用户失败", logz.Err(err))
		return nil, fmt.Errorf("获取当前用户失败")
	}
	if u == nil || u.Status != enum.StatusEnabled {
		if err = l.svctx.Cache.DeleteUserToken(ctx, id); err != nil {
			logz.Error("清理当前用户令牌失败", logz.Err(err))
		}
		return nil, ErrCurrentUserGone
	}
	return u, nil
}
