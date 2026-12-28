package user

import (
	"fmt"
	"strconv"

	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/user"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// DisableUserLogic 禁用用户业务。
type DisableUserLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewDisableUserLogic 创建禁用用户逻辑。
func NewDisableUserLogic(c httpx.Context, svctx *svc.ServiceContext) *DisableUserLogic {
	return &DisableUserLogic{c: c, svctx: svctx}
}

// DisableUser 按 ID 禁用用户。
func (l *DisableUserLogic) DisableUser(r *user.UserDisableRequest) error {
	id, _ := strconv.ParseInt(r.ID, 10, 64)
	ctx := l.c.Request.Context()

	user, err := l.svctx.Dao.User.FindByID(ctx, id)
	if err != nil {
		logz.Error("查询用户失败", logz.Err(err))
		return fmt.Errorf("禁用用户失败")
	}
	if user == nil {
		return fmt.Errorf("用户不存在")
	}
	if user.Founder == enum.FounderYes {
		return fmt.Errorf("不能禁用创始人")
	}

	if err := l.svctx.Dao.User.SwitchStatus(ctx, nil, id, enum.StatusDisabled); err != nil {
		if model.IsNotFound(err) {
			return fmt.Errorf("用户不存在")
		}
		logz.Error("禁用用户失败", logz.Err(err))
		return fmt.Errorf("禁用用户失败")
	}
	if _, err = l.svctx.Dao.User.DelCacheByID(ctx, id); err != nil {
		logz.Error("清理用户缓存失败", logz.Err(err))
		return fmt.Errorf("禁用用户失败")
	}
	if err = l.svctx.Cache.DeleteUserToken(ctx, id); err != nil {
		logz.Error("清理用户令牌失败", logz.Err(err))
		return fmt.Errorf("禁用用户失败")
	}
	return nil
}
