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

// EnableRoleLogic 启用角色业务。
type EnableRoleLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewEnableRoleLogic 创建启用角色逻辑。
func NewEnableRoleLogic(c httpx.Context, svctx *svc.ServiceContext) *EnableRoleLogic {
	return &EnableRoleLogic{c: c, svctx: svctx}
}

// EnableRole 按 ID 启用角色，并刷新 Casbin 策略。
func (l *EnableRoleLogic) EnableRole(r *role.RoleEnableRequest) error {
	id, _ := strconv.ParseInt(r.ID, 10, 64)
	ctx := l.c.Request.Context()

	role, err := l.svctx.Dao.Role.FindByID(ctx, id)
	if err != nil {
		logz.Error("查询角色失败", logz.Err(err))
		return fmt.Errorf("启用角色失败")
	}
	if role == nil {
		return fmt.Errorf("角色不存在")
	}

	if err := l.svctx.Dao.Role.SwitchStatus(ctx, nil, id, enum.StatusEnabled); err != nil {
		if model.IsNotFound(err) {
			return fmt.Errorf("角色不存在")
		}
		logz.Error("启用角色失败", logz.Err(err))
		return fmt.Errorf("启用角色失败")
	}
	if _, err = l.svctx.Dao.Role.DelCacheByID(ctx, id); err != nil {
		logz.Error("清理角色缓存失败", logz.Err(err))
		return fmt.Errorf("启用角色失败")
	}
	if _, err = l.svctx.Dao.Role.DelCacheByCode(ctx, role.Code); err != nil {
		logz.Error("清理角色缓存失败", logz.Err(err))
		return fmt.Errorf("启用角色失败")
	}
	userIDs, err := l.svctx.Dao.UserRole.FindUserIDsByRoleID(ctx, id)
	if err != nil {
		logz.Error("查询角色用户失败", logz.Err(err))
		return fmt.Errorf("启用角色失败")
	}
	for _, userID := range userIDs {
		if _, err = l.svctx.Dao.User.DelCacheByID(ctx, userID); err != nil {
			logz.Error("清理用户缓存失败", logz.Err(err))
			return fmt.Errorf("启用角色失败")
		}
	}
	if err := l.svctx.Permission.LoadCasbinPolicies(ctx); err != nil {
		logz.Error("刷新权限策略失败", logz.Err(err))
		return fmt.Errorf("启用角色失败")
	}
	return nil
}
