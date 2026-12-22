package svc

import (
	"context"
	"fmt"

	"github.com/casbin/casbin/v2"
	casbinmodel "github.com/casbin/casbin/v2/model"
	"github.com/mzjianlu/go-backstage-template/etc"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/common/types"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	permissionModel "github.com/mzjianlu/go-backstage-template/internal/model/permission"
	roleModel "github.com/mzjianlu/go-backstage-template/internal/model/role"
	"github.com/mzjianlu/gokit/syncs/atomic"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// Permission 进程内权限依赖，内部持有 Casbin 执行器。
type Permission struct {
	enforcer *atomic.Pointer[casbin.Enforcer]
	client   *model.Client
}

// NewPermission 创建权限组件（内存策略，由 LoadCasbinPolicies 灌入）。
func NewPermission(client *model.Client) *Permission {
	return &Permission{
		enforcer: atomic.ForPointer(mustNewEnforcer()),
		client:   client,
	}
}

// Enforce 使用当前完整策略集校验权限。
func (p *Permission) Enforce(sub, obj, act string) (bool, error) {
	return p.enforcer.Load().Enforce(sub, obj, act)
}

// LoadCasbinPolicies 从数据库角色-权限关联刷新 Casbin 策略。
// 先在新执行器上装完整份策略，再替换正在使用的执行器，避免清空后的空窗。
func (p *Permission) LoadCasbinPolicies(ctx context.Context) error {
	if p == nil {
		return fmt.Errorf("Casbin 未初始化")
	}
	if p.client == nil {
		return fmt.Errorf("数据库未启用")
	}

	links, err := p.client.RolePermission.Query().All(ctx)
	if err != nil {
		logz.Error("查询角色权限失败", logz.Err(err))
		return fmt.Errorf("查询角色权限失败")
	}
	roleIDs := make([]int64, 0, len(links))
	permIDs := make([]int64, 0, len(links))
	seenRole := make(map[int64]struct{}, len(links))
	seenPerm := make(map[int64]struct{}, len(links))
	for _, link := range links {
		if _, ok := seenRole[link.RoleID]; !ok {
			seenRole[link.RoleID] = struct{}{}
			roleIDs = append(roleIDs, link.RoleID)
		}
		if _, ok := seenPerm[link.PermissionID]; !ok {
			seenPerm[link.PermissionID] = struct{}{}
			permIDs = append(permIDs, link.PermissionID)
		}
	}
	roleByID := map[int64]*model.Role{}
	permByID := map[int64]*model.Permission{}
	if len(roleIDs) > 0 {
		roles, err := p.client.Role.Query().Where(roleModel.IDIn(roleIDs...)).All(ctx)
		if err != nil {
			logz.Error("查询角色失败", logz.Err(err))
			return fmt.Errorf("查询角色失败")
		}
		roleByID = make(map[int64]*model.Role, len(roles))
		for _, role := range roles {
			roleByID[role.ID] = role
		}
	}
	if len(permIDs) > 0 {
		perms, err := p.client.Permission.Query().Where(permissionModel.IDIn(permIDs...)).All(ctx)
		if err != nil {
			logz.Error("查询权限失败", logz.Err(err))
			return fmt.Errorf("查询权限失败")
		}
		permByID = make(map[int64]*model.Permission, len(perms))
		for _, perm := range perms {
			permByID[perm.ID] = perm
		}
	}

	e, err := newEnforcer()
	if err != nil {
		return err
	}
	policies := make([][]string, 0, len(links))
	for _, link := range links {
		role := roleByID[link.RoleID]
		perm := permByID[link.PermissionID]
		if role == nil || perm == nil {
			continue
		}
		if role.Status != enum.StatusEnabled || perm.Status != enum.StatusEnabled {
			continue
		}
		policies = append(policies, casbinPolicies(role.Code, perm.Resources)...)
	}
	if len(policies) > 0 {
		if _, err = e.AddPolicies(policies); err != nil {
			logz.Error("添加 Casbin 策略失败", logz.Err(err))
			return fmt.Errorf("添加 Casbin 策略失败")
		}
	}
	p.enforcer.Set(e)
	logz.Info("Casbin 策略已加载")
	return nil
}

func mustNewEnforcer() *casbin.Enforcer {
	e, err := newEnforcer()
	if err != nil {
		logz.Fatal(err.Error())
	}
	return e
}

func casbinPolicies(roleCode string, resources []types.PermissionResource) [][]string {
	out := make([][]string, 0, len(resources))
	for _, item := range resources {
		if item.Resource == "" || item.Action == "" {
			continue
		}
		out = append(out, []string{roleCode, item.Resource, item.Action})
	}
	return out
}

func newEnforcer() (*casbin.Enforcer, error) {
	m, err := casbinmodel.NewModelFromString(string(etc.Model))
	if err != nil {
		logz.Error("加载 Casbin 模型失败", logz.Err(err))
		return nil, fmt.Errorf("加载 Casbin 模型失败")
	}
	e, err := casbin.NewEnforcer(m)
	if err != nil {
		logz.Error("创建 Casbin 执行器失败", logz.Err(err))
		return nil, fmt.Errorf("创建 Casbin 执行器失败")
	}
	return e, nil
}
