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

// BulkDeleteRoleLogic 批量删除角色业务。
type BulkDeleteRoleLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewBulkDeleteRoleLogic 创建批量删除角色逻辑。
func NewBulkDeleteRoleLogic(c httpx.Context, svctx *svc.ServiceContext) *BulkDeleteRoleLogic {
	return &BulkDeleteRoleLogic{c: c, svctx: svctx}
}

// BulkDeleteRole 按主键列表批量删除角色，并刷新 Casbin 策略。
func (l *BulkDeleteRoleLogic) BulkDeleteRole(r *role.RoleBulkDeleteRequest) error {
	ctx := l.c.Request.Context()
	ids := make([]int64, 0, len(r.IDs))
	codes := make([]string, 0, len(r.IDs))
	userIDs := make([]int64, 0)
	seen := make(map[int64]struct{}, len(r.IDs))
	seenUsers := make(map[int64]struct{})
	for _, raw := range r.IDs {
		id, _ := strconv.ParseInt(raw, 10, 64)
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}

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
		found, err := l.svctx.Dao.UserRole.FindUserIDsByRoleID(ctx, id)
		if err != nil {
			logz.Error("查询角色用户失败", logz.Err(err))
			return fmt.Errorf("删除角色失败")
		}
		for _, userID := range found {
			if _, ok := seenUsers[userID]; ok {
				continue
			}
			seenUsers[userID] = struct{}{}
			userIDs = append(userIDs, userID)
		}
		ids = append(ids, id)
		codes = append(codes, exist.Code)
	}

	err := database.Transaction(ctx, l.svctx.DB.Client, func(tx *model.Tx) error {
		if err := l.svctx.Dao.RoleMenu.DeleteByRoleIDs(ctx, tx, ids); err != nil {
			return err
		}
		if err := l.svctx.Dao.RolePermission.DeleteByRoleIDs(ctx, tx, ids); err != nil {
			return err
		}
		if err := l.svctx.Dao.UserRole.DeleteByRoleIDs(ctx, tx, ids); err != nil {
			return err
		}
		return l.svctx.Dao.Role.BulkDelete(ctx, tx, ids)
	})
	if err != nil {
		if model.IsNotFound(err) {
			return fmt.Errorf("角色不存在")
		}
		logz.Error("删除角色失败", logz.Err(err))
		return fmt.Errorf("删除角色失败")
	}
	for _, id := range ids {
		if _, err := l.svctx.Dao.Role.DelCacheByID(ctx, id); err != nil {
			logz.Error("清理角色缓存失败", logz.Err(err))
			return fmt.Errorf("删除角色失败")
		}
	}
	for _, code := range codes {
		if _, err := l.svctx.Dao.Role.DelCacheByCode(ctx, code); err != nil {
			logz.Error("清理角色缓存失败", logz.Err(err))
			return fmt.Errorf("删除角色失败")
		}
	}
	for _, userID := range userIDs {
		if _, err := l.svctx.Dao.User.DelCacheByID(ctx, userID); err != nil {
			logz.Error("清理用户缓存失败", logz.Err(err))
			return fmt.Errorf("删除角色失败")
		}
		if err := l.svctx.Cache.DeleteUserToken(ctx, userID); err != nil {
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
