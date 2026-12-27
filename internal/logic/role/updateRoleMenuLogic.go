package role

import (
	"fmt"
	"strconv"

	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/role"
	database "github.com/mzjianlu/go-databasts/ent_database"
	"github.com/mzjianlu/go-databasts/snowflake"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// UpdateRoleMenuLogic 修改角色菜单业务。
type UpdateRoleMenuLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewUpdateRoleMenuLogic 创建修改角色菜单逻辑。
func NewUpdateRoleMenuLogic(c httpx.Context, svctx *svc.ServiceContext) *UpdateRoleMenuLogic {
	return &UpdateRoleMenuLogic{c: c, svctx: svctx}
}

// UpdateRoleMenu 覆盖保存角色菜单，并按菜单绑定的权限编码同步接口权限。
func (l *UpdateRoleMenuLogic) UpdateRoleMenu(r *role.RoleMenuRequest) error {
	roleID, _ := strconv.ParseInt(r.ID, 10, 64)
	ctx := l.c.Request.Context()

	role, err := l.svctx.Dao.Role.FindByID(ctx, roleID)
	if err != nil {
		logz.Error("查询角色失败", logz.Err(err))
		return fmt.Errorf("修改角色菜单失败")
	}
	if role == nil {
		return fmt.Errorf("角色不存在")
	}
	if role.Builtin == enum.FounderYes {
		return fmt.Errorf("不能编辑系统默认角色")
	}

	menuIDs := uniqueMenuIDs(r.MenuIDs)
	permissionIDs := make([]int64, 0)
	if len(menuIDs) > 0 {
		menus, err := l.svctx.Dao.Menu.FindByIDs(ctx, menuIDs)
		if err != nil {
			logz.Error("查询菜单失败", logz.Err(err))
			return fmt.Errorf("修改角色菜单失败")
		}
		if len(menus) != len(menuIDs) {
			return fmt.Errorf("菜单不存在")
		}
		codes := uniquePermissionCodes(menus)
		if len(codes) > 0 {
			perms, err := l.svctx.Dao.Permission.FindByCodes(ctx, codes)
			if err != nil {
				logz.Error("查询权限失败", logz.Err(err))
				return fmt.Errorf("修改角色菜单失败")
			}
			if len(perms) != len(codes) {
				return fmt.Errorf("权限不存在")
			}
			permissionIDs = make([]int64, len(perms))
			for i, p := range perms {
				permissionIDs[i] = p.ID
			}
		}
	}

	menuAssocIDs := make([]int64, len(menuIDs))
	for i := range menuIDs {
		menuAssocIDs[i] = snowflake.NextID()
	}
	permAssocIDs := make([]int64, len(permissionIDs))
	for i := range permissionIDs {
		permAssocIDs[i] = snowflake.NextID()
	}
	err = database.Transaction(ctx, l.svctx.DB.Client, func(tx *model.Tx) error {
		return l.svctx.Dao.Role.UpdateMenus(ctx, tx, roleID, menuIDs, menuAssocIDs, permissionIDs, permAssocIDs)
	})
	if err != nil {
		if model.IsNotFound(err) {
			return fmt.Errorf("角色不存在")
		}
		logz.Error("修改角色菜单失败", logz.Err(err))
		return fmt.Errorf("修改角色菜单失败")
	}
	if _, err = l.svctx.Dao.Role.DelCacheByID(ctx, roleID); err != nil {
		logz.Error("清理角色缓存失败", logz.Err(err))
		return fmt.Errorf("修改角色菜单失败")
	}
	if _, err = l.svctx.Dao.Role.DelCacheByCode(ctx, role.Code); err != nil {
		logz.Error("清理角色缓存失败", logz.Err(err))
		return fmt.Errorf("修改角色菜单失败")
	}

	userIDs, err := l.svctx.Dao.UserRole.FindUserIDsByRoleID(ctx, roleID)
	if err != nil {
		logz.Error("查询角色用户失败", logz.Err(err))
		return fmt.Errorf("修改角色菜单失败")
	}
	for _, userID := range userIDs {
		if _, err = l.svctx.Dao.User.DelCacheByID(ctx, userID); err != nil {
			logz.Error("清理用户缓存失败", logz.Err(err))
			return fmt.Errorf("修改角色菜单失败")
		}
		if err = l.svctx.Cache.DeleteUserToken(ctx, userID); err != nil {
			logz.Error("清理用户令牌失败", logz.Err(err))
			return fmt.Errorf("修改角色菜单失败")
		}
	}
	if err := l.svctx.Permission.LoadCasbinPolicies(ctx); err != nil {
		logz.Error("刷新权限策略失败", logz.Err(err))
		return fmt.Errorf("修改角色菜单失败")
	}
	return nil
}

func uniqueMenuIDs(ids []string) []int64 {
	out := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, s := range ids {
		id, _ := strconv.ParseInt(s, 10, 64)
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func uniquePermissionCodes(menus []*model.Menu) []string {
	out := make([]string, 0)
	seen := make(map[string]struct{})
	for _, m := range menus {
		if m == nil || m.PermissionCode == "" {
			continue
		}
		if _, ok := seen[m.PermissionCode]; ok {
			continue
		}
		seen[m.PermissionCode] = struct{}{}
		out = append(out, m.PermissionCode)
	}
	return out
}
