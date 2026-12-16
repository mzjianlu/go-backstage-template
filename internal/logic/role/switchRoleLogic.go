package role

import (
	"fmt"

	"github.com/mzjianlu/go-backstage-template/common/constant"
	"github.com/mzjianlu/go-backstage-template/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/role"
	"github.com/mzjianlu/gokit/convert/typeconv"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// SwitchRoleLogic 切换角色状态业务。
type SwitchRoleLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewSwitchRoleLogic 创建切换角色状态逻辑。
func NewSwitchRoleLogic(c httpx.Context, svctx *svc.ServiceContext) *SwitchRoleLogic {
	return &SwitchRoleLogic{c: c, svctx: svctx}
}

// SwitchRole 按 ID 更新角色启用/禁用状态，并刷新 Casbin 策略。
func (l *SwitchRoleLogic) SwitchRole(r *role.RoleSwitchRequest) error {
	id := typeconv.ParseInt64(r.ID)
	ctx := l.c.Request.Context()

	role, err := l.svctx.Dao.Role.FindByID(ctx, id)
	if err != nil {
		logz.Error("查询角色失败", logz.Err(err))
		return fmt.Errorf("切换角色状态失败")
	}
	if role == nil {
		return fmt.Errorf("角色不存在")
	}
	if r.Status == enum.StatusDisabled && role.Code == constant.AdminRoleCode {
		return fmt.Errorf("不能禁用ADMIN角色")
	}

	if err := l.svctx.Dao.Role.SwitchStatus(ctx, nil, id, r.Status); err != nil {
		if model.IsNotFound(err) {
			return fmt.Errorf("角色不存在")
		}
		logz.Error("切换角色状态失败", logz.Err(err))
		return fmt.Errorf("切换角色状态失败")
	}
	if _, err = l.svctx.Dao.Role.DelCacheByID(ctx, id); err != nil {
		logz.Error("清理角色缓存失败", logz.Err(err))
		return fmt.Errorf("切换角色状态失败")
	}
	if _, err = l.svctx.Dao.Role.DelCacheByCode(ctx, role.Code); err != nil {
		logz.Error("清理角色缓存失败", logz.Err(err))
		return fmt.Errorf("切换角色状态失败")
	}
	userIDs, err := l.svctx.Dao.UserRole.FindUserIDsByRoleID(ctx, id)
	if err != nil {
		logz.Error("查询角色用户失败", logz.Err(err))
		return fmt.Errorf("切换角色状态失败")
	}
	for _, userID := range userIDs {
		if _, err = l.svctx.Dao.User.DelCacheByID(ctx, userID); err != nil {
			logz.Error("清理用户缓存失败", logz.Err(err))
			return fmt.Errorf("切换角色状态失败")
		}
		if r.Status != enum.StatusDisabled {
			continue
		}
		if err = l.svctx.Cache.DeleteUserToken(ctx, userID); err != nil {
			logz.Error("清理用户令牌失败", logz.Err(err))
			return fmt.Errorf("切换角色状态失败")
		}
	}
	if err := l.svctx.Permission.LoadCasbinPolicies(ctx); err != nil {
		logz.Error("刷新权限策略失败", logz.Err(err))
		return fmt.Errorf("切换角色状态失败")
	}
	return nil
}
