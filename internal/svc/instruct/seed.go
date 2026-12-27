package instruct

import (
	"context"
	"fmt"

	"github.com/mzjianlu/go-backstage-template/internal/common/constant"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-databasts/snowflake"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// Seed 向空表插入超管角色、权限、菜单及关联。不创建用户。表中已有数据时拒绝执行。
func Seed(ctx context.Context, client *model.Client) error {
	if client == nil {
		return nil
	}
	if snowflake.Current() == nil {
		return fmt.Errorf("雪花节点为空")
	}

	empty, err := seedTargetsEmpty(ctx, client)
	if err != nil {
		logz.Error("检查种子表失败", logz.Err(err))
		return fmt.Errorf("检查种子表失败")
	}
	if !empty {
		err = fmt.Errorf("种子表已有数据，只向空表插入")
		logz.Error("灌入种子数据失败", logz.Err(err))
		return err
	}
	return seed(ctx, client)
}

// CatalogEmpty 报告角色、权限、菜单是否都为空。
func CatalogEmpty(ctx context.Context, client *model.Client) (bool, error) {
	if client == nil {
		return true, nil
	}
	return seedTargetsEmpty(ctx, client)
}

func seedTargetsEmpty(ctx context.Context, client *model.Client) (bool, error) {
	checks := []func(context.Context) (int, error){
		func(ctx context.Context) (int, error) { return client.Role.Query().Count(ctx) },
		func(ctx context.Context) (int, error) { return client.Permission.Query().Count(ctx) },
		func(ctx context.Context) (int, error) { return client.Menu.Query().Count(ctx) },
	}
	for _, count := range checks {
		n, err := count(ctx)
		if err != nil {
			return false, err
		}
		if n > 0 {
			return false, nil
		}
	}
	return true, nil
}

func seed(ctx context.Context, client *model.Client) error {
	tx, err := client.Tx(ctx)
	if err != nil {
		logz.Error("开启种子事务失败", logz.Err(err))
		return fmt.Errorf("开启种子事务失败")
	}
	defer func() {
		if v := recover(); v != nil {
			_ = tx.Rollback()
			panic(v)
		}
	}()

	logz.Info("开始灌入种子数据")
	tc := tx.Client()

	if err := func() error {
		adminRole, err := createAdminRole(ctx, tc)
		if err != nil {
			return err
		}
		perms, err := createPermissions(ctx, tc)
		if err != nil {
			return err
		}
		menus, err := createMenus(ctx, tc, perms)
		if err != nil {
			return err
		}
		if err = createRolePermissions(ctx, tc, adminRole.ID, perms); err != nil {
			return err
		}
		return createRoleMenus(ctx, tc, adminRole.ID, menus)
	}(); err != nil {
		if rerr := tx.Rollback(); rerr != nil {
			logz.Error("回滚种子事务失败", logz.Err(fmt.Errorf("%w: %w", err, rerr)))
			return fmt.Errorf("回滚种子事务失败")
		}
		return err
	}

	if err = tx.Commit(); err != nil {
		logz.Error("提交种子事务失败", logz.Err(err))
		return fmt.Errorf("提交种子事务失败")
	}

	logz.Info("种子数据灌入完成")
	return nil
}

func createAdminRole(ctx context.Context, client *model.Client) (*model.Role, error) {
	created, err := client.Role.Create().
		SetID(snowflake.NextID()).
		SetName(roleAdminName).
		SetCode(constant.AdminRoleCode).
		SetDescription(roleAdminDescription).
		SetStatus(enum.StatusEnabled).
		SetBuiltin(enum.FounderYes).
		Save(ctx)
	if err != nil {
		logz.Error("创建管理员角色失败", logz.Err(err))
		return nil, fmt.Errorf("创建管理员角色失败")
	}
	logz.Info("已创建角色", logz.String("code", constant.AdminRoleCode), logz.Int64("id", created.ID))
	return created, nil
}

func createPermissions(ctx context.Context, client *model.Client) ([]*model.Permission, error) {
	defs, err := loadPermissionDefs()
	if err != nil {
		logz.Error("加载权限种子失败", logz.Err(err))
		return nil, err
	}

	out := make([]*model.Permission, 0, len(defs))
	for _, d := range defs {
		created, err := client.Permission.Create().
			SetID(snowflake.NextID()).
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
		out = append(out, created)
	}
	return out, nil
}

func createMenus(ctx context.Context, client *model.Client, perms []*model.Permission) ([]*model.Menu, error) {
	defs, err := loadMenuDefs()
	if err != nil {
		logz.Error("加载菜单种子失败", logz.Err(err))
		return nil, err
	}
	codes := make(map[string]struct{}, len(perms))
	for _, p := range perms {
		if p != nil {
			codes[p.Code] = struct{}{}
		}
	}
	if err := validateMenuPermissions(defs, codes); err != nil {
		logz.Error("校验菜单权限编码失败", logz.Err(err))
		return nil, err
	}

	out := make([]*model.Menu, 0)
	for _, d := range defs {
		menus, err := createMenuTree(ctx, client, 0, d)
		if err != nil {
			return nil, err
		}
		out = append(out, menus...)
	}
	return out, nil
}

func createMenuTree(
	ctx context.Context,
	client *model.Client,
	parentID int64,
	def menuDef,
) ([]*model.Menu, error) {
	created, err := createMenu(ctx, client, parentID, def.Name, def.Type, def.Path, def.Permission, def.Sort)
	if err != nil {
		return nil, err
	}

	out := []*model.Menu{created}
	for _, child := range def.Children {
		menus, err := createMenuTree(ctx, client, created.ID, child)
		if err != nil {
			return nil, err
		}
		out = append(out, menus...)
	}
	return out, nil
}

func createMenu(
	ctx context.Context,
	client *model.Client,
	parentID int64,
	name string,
	typ enum.MenuType,
	path, permissionCode string,
	sort int,
) (*model.Menu, error) {
	builder := client.Menu.Create().
		SetID(snowflake.NextID()).
		SetParentID(parentID).
		SetName(name).
		SetType(typ).
		SetPath(path).
		SetSort(sort).
		SetStatus(enum.StatusEnabled)
	if permissionCode != "" {
		builder.SetPermissionCode(permissionCode)
	}
	created, err := builder.Save(ctx)
	if err != nil {
		logz.Error("创建菜单失败", logz.String("name", name), logz.Err(err))
		return nil, fmt.Errorf("创建菜单失败")
	}
	logz.Info("已创建菜单", logz.String("name", name), logz.Int64("id", created.ID))
	return created, nil
}

func createRolePermissions(ctx context.Context, client *model.Client, roleID int64, perms []*model.Permission) error {
	for _, p := range perms {
		_, err := client.RolePermission.Create().
			SetID(snowflake.NextID()).
			SetRoleID(roleID).
			SetPermissionID(p.ID).
			Save(ctx)
		if err != nil {
			logz.Error("创建角色权限关联失败", logz.Int64("role_id", roleID), logz.Int64("permission_id", p.ID), logz.Err(err))
			return fmt.Errorf("创建角色权限关联失败")
		}
	}
	return nil
}

func createRoleMenus(ctx context.Context, client *model.Client, roleID int64, menus []*model.Menu) error {
	for _, m := range menus {
		_, err := client.RoleMenu.Create().
			SetID(snowflake.NextID()).
			SetRoleID(roleID).
			SetMenuID(m.ID).
			Save(ctx)
		if err != nil {
			logz.Error("创建角色菜单关联失败", logz.Int64("role_id", roleID), logz.Int64("menu_id", m.ID), logz.Err(err))
			return fmt.Errorf("创建角色菜单关联失败")
		}
	}
	return nil
}
