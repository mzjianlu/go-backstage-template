package user

import (
	"fmt"

	"github.com/mzjianlu/go-backstage-template/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/user"
	"github.com/mzjianlu/gokit/convert/typeconv"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// SwitchUserLogic 切换用户状态业务。
type SwitchUserLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewSwitchUserLogic 创建切换用户状态逻辑。
func NewSwitchUserLogic(c httpx.Context, svctx *svc.ServiceContext) *SwitchUserLogic {
	return &SwitchUserLogic{c: c, svctx: svctx}
}

// SwitchUser 按 ID 更新用户启用/禁用状态。
func (l *SwitchUserLogic) SwitchUser(r *user.UserSwitchRequest) error {
	id := typeconv.ParseInt64(r.ID)
	ctx := l.c.Request.Context()

	user, err := l.svctx.Dao.User.FindByID(ctx, id)
	if err != nil {
		logz.Error("查询用户失败", logz.Err(err))
		return fmt.Errorf("切换用户状态失败")
	}
	if user == nil {
		return fmt.Errorf("用户不存在")
	}
	if r.Status == enum.StatusDisabled && user.Founder == enum.FounderYes {
		return fmt.Errorf("不能禁用创始人")
	}

	if err := l.svctx.Dao.User.SwitchStatus(ctx, nil, id, r.Status); err != nil {
		if model.IsNotFound(err) {
			return fmt.Errorf("用户不存在")
		}
		logz.Error("切换用户状态失败", logz.Err(err))
		return fmt.Errorf("切换用户状态失败")
	}
	if _, err = l.svctx.Dao.User.DelCacheByID(ctx, id); err != nil {
		logz.Error("清理用户缓存失败", logz.Err(err))
		return fmt.Errorf("切换用户状态失败")
	}
	if r.Status == enum.StatusDisabled {
		if err = l.svctx.Cache.DeleteUserToken(ctx, id); err != nil {
			logz.Error("清理用户令牌失败", logz.Err(err))
			return fmt.Errorf("切换用户状态失败")
		}
	}
	return nil
}
