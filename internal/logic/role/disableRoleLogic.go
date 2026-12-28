package role

import (
	"fmt"
	"strconv"

	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/role"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// DisableRoleLogic 禁用角色业务。
type DisableRoleLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewDisableRoleLogic 创建禁用角色逻辑。
func NewDisableRoleLogic(c httpx.Context, svctx *svc.ServiceContext) *DisableRoleLogic {
	return &DisableRoleLogic{c: c, svctx: svctx}
}

// DisableRole 按 ID 禁用角色，并刷新 Casbin 策略。
func (l *DisableRoleLogic) DisableRole(r *role.RoleDisableRequest) error {
	id, _ := strconv.ParseInt(r.ID, 10, 64)
	ctx := l.c.Request.Context()

	role, err := l.svctx.Dao.Role.FindByID(ctx, id)
	if err != nil {
		logz.Error("查询角色失败", logz.Err(err))
		return fmt.Errorf("禁用角色失败")
	}
	if role == nil {
		return fmt.Errorf("角色不存在")
	}
	if role.Builtin == enum.FounderYes {
		return fmt.Errorf("不能禁用系统默认角色")
	}

	if err := l.svctx.Dao.Role.SwitchStatus(ctx, nil, id, enum.StatusDisabled); err != nil {
		if model.IsNotFound(err) {
			return fmt.Errorf("角色不存在")
		}
		logz.Error("禁用角色失败", logz.Err(err))
		return fmt.Errorf("禁用角色失败")
	}
	if _, err = l.svctx.Dao.Role.DelCacheByID(ctx, id); err != nil {
		logz.Error("清理角色缓存失败", logz.Err(err))
		return fmt.Errorf("禁用角色失败")
	}
	if _, err = l.svctx.Dao.Role.DelCacheByCode(ctx, role.Code); err != nil {
		logz.Error("清理角色缓存失败", logz.Err(err))
		return fmt.Errorf("禁用角色失败")
	}
	userIDs, err := l.svctx.Dao.UserRole.FindUserIDsByRoleID(ctx, id)
	if err != nil {
		logz.Error("查询角色用户失败", logz.Err(err))
		return fmt.Errorf("禁用角色失败")
	}
	for _, userID := range userIDs {
		if _, err = l.svctx.Dao.User.DelCacheByID(ctx, userID); err != nil {
			logz.Error("清理用户缓存失败", logz.Err(err))
			return fmt.Errorf("禁用角色失败")
		}
		if err = l.svctx.Cache.DeleteUserToken(ctx, userID); err != nil {
			logz.Error("清理用户令牌失败", logz.Err(err))
			return fmt.Errorf("禁用角色失败")
		}
	}
	if err := l.svctx.Permission.LoadCasbinPolicies(ctx); err != nil {
		logz.Error("刷新权限策略失败", logz.Err(err))
		return fmt.Errorf("禁用角色失败")
	}
	return nil
}
