package instruct

import (
	"context"
	"fmt"

	"github.com/mzjianlu/go-backstage-template/internal/common/constant"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	menuModel "github.com/mzjianlu/go-backstage-template/internal/model/menu"
	permissionModel "github.com/mzjianlu/go-backstage-template/internal/model/permission"
	roleModel "github.com/mzjianlu/go-backstage-template/internal/model/role"
	roleMenuModel "github.com/mzjianlu/go-backstage-template/internal/model/rolemenu"
	rolePermissionModel "github.com/mzjianlu/go-backstage-template/internal/model/rolepermission"
	"github.com/mzjianlu/gokit/snowflake"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// Update 按 permissions.json、menus.json 全量同步权限与菜单。
// 权限以 code 为键，菜单以 path 为键：已存在则更新字段，不存在则插入并补齐超管关联；
// JSON 中已移除的行会先删角色关联再删除，避免旧接口或旧菜单残留。
// 非超管角色的接口权限按当前角色菜单上的 permission_code 覆盖写入。
func Update(ctx context.Context, client *model.Client, node *snowflake.Node) error {
	if client == nil {
		return nil
	}
	if node == nil {
		return fmt.Errorf("雪花节点为空")
	}

	permDefs, err := loadPermissionDefs()
	if err != nil {
		logz.Error("加载权限种子失败", logz.Err(err))
		return err
	}
	menuDefs, err := loadMenuDefs()
	if err != nil {
		logz.Error("加载菜单种子失败", logz.Err(err))
		return err
	}
	if err := validateMenuPermissions(menuDefs, permissionCodeSet(permDefs)); err != nil {
		logz.Error("校验菜单权限编码失败", logz.Err(err))
		return err
	}

	tx, err := client.Tx(ctx)
	if err != nil {
		logz.Error("开启更新事务失败", logz.Err(err))
		return fmt.Errorf("开启更新事务失败")
	}
	defer func() {
		if v := recover(); v != nil {
			_ = tx.Rollback()
			panic(v)
		}
	}()

	logz.Info("开始同步权限与菜单", logz.Int("permissions", len(permDefs)), logz.Int("menus", len(menuDefs)))
	tc := tx.Client()

	if err := syncPermissions(ctx, tc, node, permDefs); err != nil {
		return rollbackUpdate(tx, err)
	}
	if err := syncMenus(ctx, tc, node, menuDefs); err != nil {
		return rollbackUpdate(tx, err)
	}
	if err := syncRolePermissionsFromMenus(ctx, tc, node); err != nil {
		return rollbackUpdate(tx, err)
	}

	if err = tx.Commit(); err != nil {
		logz.Error("提交更新事务失败", logz.Err(err))
		return fmt.Errorf("提交更新事务失败")
	}

	logz.Info("权限与菜单同步完成")
	return nil
}

func rollbackUpdate(tx *model.Tx, err error) error {
	if rerr := tx.Rollback(); rerr != nil {
		logz.Error("回滚更新事务失败", logz.Err(fmt.Errorf("%w: %w", err, rerr)))
		return fmt.Errorf("回滚更新事务失败")
	}
	return err
}

func syncPermissions(ctx context.Context, client *model.Client, node *snowflake.Node, defs []permissionDef) error {
	adminRole, err := client.Role.Query().Where(roleModel.CodeEQ(constant.AdminRoleCode)).Only(ctx)
	if err != nil {
		if model.IsNotFound(err) {
			return fmt.Errorf("未找到超管角色 %s", constant.AdminRoleCode)
		}
		logz.Error("查询超管角色失败", logz.Err(err))
		return fmt.Errorf("查询超管角色失败")
	}

	keep := make(map[string]struct{}, len(defs))
	for _, d := range defs {
		keep[d.Code] = struct{}{}
		perm, err := upsertPermission(ctx, client, node, d)
		if err != nil {
			return err
		}
		if err = ensureAdminRolePermission(ctx, client, node, adminRole.ID, perm.ID); err != nil {
			return err
		}
	}
	return prunePermissions(ctx, client, keep)
}

func prunePermissions(ctx context.Context, client *model.Client, keep map[string]struct{}) error {
	all, err := client.Permission.Query().All(ctx)
	if err != nil {
		logz.Error("查询全部权限失败", logz.Err(err))
		return fmt.Errorf("查询全部权限失败")
	}

	for _, p := range all {
		if _, ok := keep[p.Code]; ok {
			continue
		}

		n, err := client.RolePermission.Delete().
			Where(rolePermissionModel.PermissionIDEQ(p.ID)).
			Exec(ctx)
		if err != nil {
			logz.Error("删除角色权限关联失败", logz.String("code", p.Code), logz.Err(err))
			return fmt.Errorf("删除角色权限关联失败")
		}
		if err = client.Permission.DeleteOneID(p.ID).Exec(ctx); err != nil {
			logz.Error("删除权限失败", logz.String("code", p.Code), logz.Err(err))
			return fmt.Errorf("删除权限失败")
		}
		logz.Info("已删除权限", logz.String("code", p.Code), logz.Int64("id", p.ID), logz.Int("role_links", n))
	}
	return nil
}

func syncMenus(ctx context.Context, client *model.Client, node *snowflake.Node, defs []menuDef) error {
	adminRole, err := client.Role.Query().Where(roleModel.CodeEQ(constant.AdminRoleCode)).Only(ctx)
	if err != nil {
		if model.IsNotFound(err) {
			return fmt.Errorf("未找到超管角色 %s", constant.AdminRoleCode)
		}
		logz.Error("查询超管角色失败", logz.Err(err))
		return fmt.Errorf("查询超管角色失败")
	}

	keep := make(map[string]struct{})
	for _, d := range defs {
		if err = upsertMenuTree(ctx, client, node, adminRole.ID, 0, d, keep); err != nil {
			return err
		}
	}
	return pruneMenus(ctx, client, keep)
}

func upsertMenuTree(
	ctx context.Context,
	client *model.Client,
	node *snowflake.Node,
	roleID, parentID int64,
	def menuDef,
	keep map[string]struct{},
) error {
	keep[def.Path] = struct{}{}
	menu, err := upsertMenu(ctx, client, node, parentID, def)
	if err != nil {
		return err
	}
	if err = ensureAdminRoleMenu(ctx, client, node, roleID, menu.ID); err != nil {
		return err
	}
	for _, child := range def.Children {
		if err = upsertMenuTree(ctx, client, node, roleID, menu.ID, child, keep); err != nil {
			return err
		}
	}
	return nil
}

func upsertMenu(ctx context.Context, client *model.Client, node *snowflake.Node, parentID int64, d menuDef) (*model.Menu, error) {
	exist, err := client.Menu.Query().Where(menuModel.PathEQ(d.Path)).Only(ctx)
	if err == nil {
		if exist.ParentID == parentID && exist.Name == d.Name && exist.Type == d.Type && exist.Sort == d.Sort && exist.PermissionCode == d.Permission {
			return exist, nil
		}
		upd := client.Menu.UpdateOneID(exist.ID).
			SetParentID(parentID).
			SetName(d.Name).
			SetType(d.Type).
			SetSort(d.Sort)
		if d.Permission == "" {
			upd.ClearPermissionCode()
		} else {
			upd.SetPermissionCode(d.Permission)
		}
		updated, err := upd.Save(ctx)
		if err != nil {
			logz.Error("更新菜单失败", logz.String("path", d.Path), logz.Err(err))
			return nil, fmt.Errorf("更新菜单失败")
		}
		logz.Info("已更新菜单", logz.String("path", d.Path), logz.Int64("id", updated.ID))
		return updated, nil
	}
	if !model.IsNotFound(err) {
		logz.Error("查询菜单失败", logz.String("path", d.Path), logz.Err(err))
		return nil, fmt.Errorf("查询菜单失败")
	}

	builder := client.Menu.Create().
		SetID(node.NextID()).
		SetParentID(parentID).
		SetName(d.Name).
		SetType(d.Type).
		SetPath(d.Path).
		SetSort(d.Sort).
		SetStatus(enum.StatusEnabled)
	if d.Permission != "" {
		builder.SetPermissionCode(d.Permission)
	}
	created, err := builder.Save(ctx)
	if err != nil {
		logz.Error("创建菜单失败", logz.String("path", d.Path), logz.Err(err))
		return nil, fmt.Errorf("创建菜单失败")
	}
	logz.Info("已创建菜单", logz.String("path", d.Path), logz.Int64("id", created.ID))
	return created, nil
}

func ensureAdminRoleMenu(ctx context.Context, client *model.Client, node *snowflake.Node, roleID, menuID int64) error {
	exist, err := client.RoleMenu.Query().
		Where(
			roleMenuModel.RoleIDEQ(roleID),
			roleMenuModel.MenuIDEQ(menuID),
		).
		Only(ctx)
	if err == nil {
		_ = exist
		return nil
	}
	if !model.IsNotFound(err) {
		logz.Error("查询角色菜单关联失败", logz.Err(err))
		return fmt.Errorf("查询角色菜单关联失败")
	}

	_, err = client.RoleMenu.Create().
		SetID(node.NextID()).
		SetRoleID(roleID).
		SetMenuID(menuID).
		Save(ctx)
	if err != nil {
		logz.Error("创建角色菜单关联失败", logz.Int64("role_id", roleID), logz.Int64("menu_id", menuID), logz.Err(err))
		return fmt.Errorf("创建角色菜单关联失败")
	}
	return nil
}

func pruneMenus(ctx context.Context, client *model.Client, keep map[string]struct{}) error {
	all, err := client.Menu.Query().All(ctx)
	if err != nil {
		logz.Error("查询全部菜单失败", logz.Err(err))
		return fmt.Errorf("查询全部菜单失败")
	}

	for _, m := range all {
		if _, ok := keep[m.Path]; ok {
			continue
		}

		n, err := client.RoleMenu.Delete().
			Where(roleMenuModel.MenuIDEQ(m.ID)).
			Exec(ctx)
		if err != nil {
			logz.Error("删除角色菜单关联失败", logz.String("path", m.Path), logz.Err(err))
			return fmt.Errorf("删除角色菜单关联失败")
		}
		if err = client.Menu.DeleteOneID(m.ID).Exec(ctx); err != nil {
			logz.Error("删除菜单失败", logz.String("path", m.Path), logz.Err(err))
			return fmt.Errorf("删除菜单失败")
		}
		logz.Info("已删除菜单", logz.String("path", m.Path), logz.Int64("id", m.ID), logz.Int("role_links", n))
	}
	return nil
}

func upsertPermission(ctx context.Context, client *model.Client, node *snowflake.Node, d permissionDef) (*model.Permission, error) {
	exist, err := client.Permission.Query().Where(permissionModel.CodeEQ(d.Code)).Only(ctx)
	if err == nil {
		if exist.Name == d.Name && resourcesEqual(exist.Resources, d.Resources) {
			return exist, nil
		}
		updated, err := client.Permission.UpdateOneID(exist.ID).
			SetName(d.Name).
			SetResources(d.Resources).
			Save(ctx)
		if err != nil {
			logz.Error("更新权限失败", logz.String("code", d.Code), logz.Err(err))
			return nil, fmt.Errorf("更新权限失败")
		}
		logz.Info("已更新权限", logz.String("code", d.Code), logz.Int64("id", updated.ID))
		return updated, nil
	}
	if !model.IsNotFound(err) {
		logz.Error("查询权限失败", logz.String("code", d.Code), logz.Err(err))
		return nil, fmt.Errorf("查询权限失败")
	}

	created, err := client.Permission.Create().
		SetID(node.NextID()).
		SetCode(d.Code).
		SetName(d.Name).
		SetResources(d.Resources).
		SetStatus(enum.StatusEnabled).
		Save(ctx)
	if err != nil {
		logz.Error("创建权限失败", logz.String("code", d.Code), logz.Err(err))
		return nil, fmt.Errorf("创建权限失败")
	}
	logz.Info("已创建权限", logz.String("code", d.Code), logz.Int64("id", created.ID))
	return created, nil
}

func ensureAdminRolePermission(ctx context.Context, client *model.Client, node *snowflake.Node, roleID, permissionID int64) error {
	exist, err := client.RolePermission.Query().
		Where(
			rolePermissionModel.RoleIDEQ(roleID),
			rolePermissionModel.PermissionIDEQ(permissionID),
		).
		Only(ctx)
	if err == nil {
		_ = exist
		return nil
	}
	if !model.IsNotFound(err) {
		logz.Error("查询角色权限关联失败", logz.Err(err))
		return fmt.Errorf("查询角色权限关联失败")
	}

	_, err = client.RolePermission.Create().
		SetID(node.NextID()).
		SetRoleID(roleID).
		SetPermissionID(permissionID).
		Save(ctx)
	if err != nil {
		logz.Error("创建角色权限关联失败", logz.Int64("role_id", roleID), logz.Int64("permission_id", permissionID), logz.Err(err))
		return fmt.Errorf("创建角色权限关联失败")
	}
	return nil
}

func syncRolePermissionsFromMenus(ctx context.Context, client *model.Client, node *snowflake.Node) error {
	roles, err := client.Role.Query().All(ctx)
	if err != nil {
		logz.Error("查询角色失败", logz.Err(err))
		return fmt.Errorf("查询角色失败")
	}

	for _, role := range roles {
		if role.Code == constant.AdminRoleCode {
			continue
		}
		links, err := client.RoleMenu.Query().Where(roleMenuModel.RoleIDEQ(role.ID)).All(ctx)
		if err != nil {
			logz.Error("查询角色菜单失败", logz.String("code", role.Code), logz.Err(err))
			return fmt.Errorf("查询角色菜单失败")
		}
		menuIDs := make([]int64, 0, len(links))
		seenMenu := make(map[int64]struct{}, len(links))
		for _, link := range links {
			if _, ok := seenMenu[link.MenuID]; ok {
				continue
			}
			seenMenu[link.MenuID] = struct{}{}
			menuIDs = append(menuIDs, link.MenuID)
		}
		var menus []*model.Menu
		if len(menuIDs) > 0 {
			menus, err = client.Menu.Query().Where(menuModel.IDIn(menuIDs...)).All(ctx)
		}
		if err != nil {
			logz.Error("查询角色菜单失败", logz.String("code", role.Code), logz.Err(err))
			return fmt.Errorf("查询角色菜单失败")
		}

		codes := make([]string, 0)
		seen := make(map[string]struct{})
		for _, m := range menus {
			if m == nil || m.PermissionCode == "" {
				continue
			}
			if _, ok := seen[m.PermissionCode]; ok {
				continue
			}
			seen[m.PermissionCode] = struct{}{}
			codes = append(codes, m.PermissionCode)
		}

		if _, err = client.RolePermission.Delete().Where(rolePermissionModel.RoleIDEQ(role.ID)).Exec(ctx); err != nil {
			logz.Error("删除角色权限关联失败", logz.String("code", role.Code), logz.Err(err))
			return fmt.Errorf("删除角色权限关联失败")
		}
		if len(codes) == 0 {
			continue
		}

		perms, err := client.Permission.Query().Where(permissionModel.CodeIn(codes...)).All(ctx)
		if err != nil {
			logz.Error("查询角色权限失败", logz.String("code", role.Code), logz.Err(err))
			return fmt.Errorf("查询角色权限失败")
		}
		if len(perms) != len(codes) {
			return fmt.Errorf("角色 %s 菜单绑定的权限不存在", role.Code)
		}
		for _, p := range perms {
			_, err = client.RolePermission.Create().
				SetID(node.NextID()).
				SetRoleID(role.ID).
				SetPermissionID(p.ID).
				Save(ctx)
			if err != nil {
				logz.Error("创建角色权限关联失败", logz.String("code", role.Code), logz.Err(err))
				return fmt.Errorf("创建角色权限关联失败")
			}
		}
		logz.Info("已按菜单同步角色权限", logz.String("code", role.Code), logz.Int("permissions", len(perms)))
	}
	return nil
}
