package role

import (
	"fmt"
	"strconv"

	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/role"
	database "github.com/mzjianlu/go-databasts/ent_database"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// DeleteRoleLogic 删除单个角色业务。
type DeleteRoleLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewDeleteRoleLogic 创建删除单个角色逻辑。
func NewDeleteRoleLogic(c httpx.Context, svctx *svc.ServiceContext) *DeleteRoleLogic {
	return &DeleteRoleLogic{c: c, svctx: svctx}
}

// DeleteRole 按主键删除单个角色，并刷新 Casbin 策略。
func (l *DeleteRoleLogic) DeleteRole(r *role.RoleDeleteRequest) error {
	ctx := l.c.Request.Context()
	id, _ := strconv.ParseInt(r.ID, 10, 64)

	exist, err := l.svctx.Dao.Role.FindByID(ctx, id)
	if err != nil {
		logz.Error("查询角色失败", logz.Err(err))
		return fmt.Errorf("删除角色失败")
	}
	if exist == nil {
		return fmt.Errorf("角色不存在")
	}
	if exist.Builtin == enum.FounderYes {
		return fmt.Errorf("不能删除系统默认角色")
	}

	userIDs, err := l.svctx.Dao.UserRole.FindUserIDsByRoleID(ctx, id)
	if err != nil {
		logz.Error("查询角色用户失败", logz.Err(err))
		return fmt.Errorf("删除角色失败")
	}
	err = database.Transaction(ctx, l.svctx.DB.Client, func(tx *model.Tx) error {
		if err := l.svctx.Dao.RoleMenu.DeleteByRoleID(ctx, tx, id); err != nil {
			return err
		}
		if err := l.svctx.Dao.RolePermission.DeleteByRoleID(ctx, tx, id); err != nil {
			return err
		}
		if err := l.svctx.Dao.UserRole.DeleteByRoleID(ctx, tx, id); err != nil {
			return err
		}
		return l.svctx.Dao.Role.Delete(ctx, tx, id)
	})
	if err != nil {
		if model.IsNotFound(err) {
			return fmt.Errorf("角色不存在")
		}
		logz.Error("删除角色失败", logz.Err(err))
		return fmt.Errorf("删除角色失败")
	}
	if _, err := l.svctx.Dao.Role.DelCacheByID(ctx, id); err != nil {
		logz.Error("清理角色缓存失败", logz.Err(err))
		return fmt.Errorf("删除角色失败")
	}
	if _, err := l.svctx.Dao.Role.DelCacheByCode(ctx, exist.Code); err != nil {
		logz.Error("清理角色缓存失败", logz.Err(err))
		return fmt.Errorf("删除角色失败")
	}
	for _, userID := range userIDs {
		if _, err = l.svctx.Dao.User.DelCacheByID(ctx, userID); err != nil {
			logz.Error("清理用户缓存失败", logz.Err(err))
			return fmt.Errorf("删除角色失败")
		}
		if err = l.svctx.Cache.DeleteUserToken(ctx, userID); err != nil {
			logz.Error("清理用户令牌失败", logz.Err(err))
			return fmt.Errorf("删除角色失败")
		}
	}
	if err := l.svctx.Permission.LoadCasbinPolicies(ctx); err != nil {
		logz.Error("刷新权限策略失败", logz.Err(err))
		return fmt.Errorf("删除角色失败")
	}
	return nil
}
