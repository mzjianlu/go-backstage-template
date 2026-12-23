package role

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	menuDto "github.com/mzjianlu/go-backstage-template/internal/dto/menu"
	roleDto "github.com/mzjianlu/go-backstage-template/internal/dto/role"
	menuMapper "github.com/mzjianlu/go-backstage-template/internal/mapper/menu"
	roleMapper "github.com/mzjianlu/go-backstage-template/internal/mapper/role"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	menuModel "github.com/mzjianlu/go-backstage-template/internal/model/menu"
	roleModel "github.com/mzjianlu/go-backstage-template/internal/model/role"
	roleMenuModel "github.com/mzjianlu/go-backstage-template/internal/model/rolemenu"
	rolePermissionModel "github.com/mzjianlu/go-backstage-template/internal/model/rolepermission"
	userRoleModel "github.com/mzjianlu/go-backstage-template/internal/model/userrole"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/role"
	"github.com/mzjianlu/go-backstage-template/internal/types/resp"
	"github.com/mzjianlu/go-redis/client"
	"github.com/mzjianlu/gokit/system"
)

// Dao 角色表数据访问。
type Dao struct {
	client   *model.Client
	rdb      *client.Cache
	cacheKey string
	expire   time.Duration
}

// New 创建角色 Dao。
func New(client *model.Client, rdb *client.Cache, keyPrefix string) *Dao {
	return &Dao{
		client:   client,
		rdb:      rdb,
		cacheKey: keyPrefix + "Role:",
		expire:   time.Hour,
	}
}

func (d *Dao) db(tx *model.Tx) *model.Client {
	if tx != nil {
		return tx.Client()
	}
	return d.client
}

// Create 创建角色，状态固定为启用。返回不含菜单的 RoleDto。tx 为空时直接使用 client。
func (d *Dao) Create(ctx context.Context, tx *model.Tx, r *model.Role) (*roleDto.RoleDto, error) {
	builder := d.db(tx).Role.Create().
		SetID(r.ID).
		SetName(r.Name).
		SetCode(r.Code).
		SetStatus(enum.StatusEnabled).
		SetBuiltin(enum.FounderNo)
	if r.Description != "" {
		builder.SetDescription(r.Description)
	}
	created, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	out := roleMapper.RoleConverDto(created, nil)
	return &out, nil
}

// Delete 按主键删除单个角色及其菜单、权限、用户关联。tx 为空时直接使用 client。
func (d *Dao) Delete(ctx context.Context, tx *model.Tx, id int64) error {
	c := d.db(tx)
	if _, err := c.RoleMenu.Delete().Where(roleMenuModel.RoleIDEQ(id)).Exec(ctx); err != nil {
		return err
	}
	if _, err := c.RolePermission.Delete().Where(rolePermissionModel.RoleIDEQ(id)).Exec(ctx); err != nil {
		return err
	}
	if _, err := c.UserRole.Delete().Where(userRoleModel.RoleIDEQ(id)).Exec(ctx); err != nil {
		return err
	}
	_, err := c.Role.Delete().Where(roleModel.ID(id)).Exec(ctx)
	return err
}

// BulkDelete 按主键列表删除角色及其菜单、权限、用户关联。tx 为空时直接使用 client。
func (d *Dao) BulkDelete(ctx context.Context, tx *model.Tx, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	c := d.db(tx)
	if _, err := c.RoleMenu.Delete().Where(roleMenuModel.RoleIDIn(ids...)).Exec(ctx); err != nil {
		return err
	}
	if _, err := c.RolePermission.Delete().Where(rolePermissionModel.RoleIDIn(ids...)).Exec(ctx); err != nil {
		return err
	}
	if _, err := c.UserRole.Delete().Where(userRoleModel.RoleIDIn(ids...)).Exec(ctx); err != nil {
		return err
	}
	_, err := c.Role.Delete().Where(roleModel.IDIn(ids...)).Exec(ctx)
	return err
}

// Update 仅更新角色名称和描述。tx 为空时直接使用 client。
func (d *Dao) Update(ctx context.Context, tx *model.Tx, r *model.Role) error {
	return d.db(tx).Role.UpdateOneID(r.ID).
		SetName(r.Name).
		SetDescription(r.Description).
		Exec(ctx)
}

// SwitchStatus 按主键更新角色状态。tx 为空时直接使用 client。
func (d *Dao) SwitchStatus(ctx context.Context, tx *model.Tx, id int64, status enum.Status) error {
	return d.db(tx).Role.UpdateOneID(id).SetStatus(status).Exec(ctx)
}

// UpdateMenus 覆盖角色菜单与对应接口权限关联。tx 为空时直接使用 client。
func (d *Dao) UpdateMenus(ctx context.Context, tx *model.Tx, roleID int64, menuIDs, menuAssocIDs, permissionIDs, permAssocIDs []int64) error {
	c := d.db(tx)
	if _, err := c.Role.Get(ctx, roleID); err != nil {
		return err
	}
	if _, err := c.RoleMenu.Delete().Where(roleMenuModel.RoleIDEQ(roleID)).Exec(ctx); err != nil {
		return err
	}
	if _, err := c.RolePermission.Delete().Where(rolePermissionModel.RoleIDEQ(roleID)).Exec(ctx); err != nil {
		return err
	}
	if len(menuIDs) > 0 {
		builders := make([]*model.RoleMenuCreate, 0, len(menuIDs))
		for i, menuID := range menuIDs {
			builders = append(builders, c.RoleMenu.Create().
				SetID(menuAssocIDs[i]).
				SetRoleID(roleID).
				SetMenuID(menuID))
		}
		if err := c.RoleMenu.CreateBulk(builders...).Exec(ctx); err != nil {
			return err
		}
	}
	if len(permissionIDs) == 0 {
		return nil
	}
	builders := make([]*model.RolePermissionCreate, 0, len(permissionIDs))
	for i, permissionID := range permissionIDs {
		builders = append(builders, c.RolePermission.Create().
			SetID(permAssocIDs[i]).
			SetRoleID(roleID).
			SetPermissionID(permissionID))
	}
	return c.RolePermission.CreateBulk(builders...).Exec(ctx)
}

// CountByIDs 按主键统计存在的角色数量。
func (d *Dao) CountByIDs(ctx context.Context, ids []int64) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	return d.client.Role.Query().Where(roleModel.IDIn(ids...)).Count(ctx)
}

// FindByCode 按角色编码查询；通过 SetSql 读缓存，未命中则查库并回写。
// 缓存不可用时返回系统错误，不打穿数据库。不存在时返回 nil, nil。
func (d *Dao) FindByCode(ctx context.Context, code string) (*roleDto.RoleDto, error) {
	key := d.cacheKey + system.CallerName() + ":" + code

	var out roleDto.RoleDto
	err := d.rdb.SetSql(ctx, key, &out, func(ctx context.Context) (any, error) {
		r, err := d.client.Role.Query().Where(roleModel.CodeEQ(code)).Only(ctx)
		if err != nil {
			return nil, err
		}
		dtoOut := roleMapper.RoleConverDto(r, nil)
		return &dtoOut, nil
	}, d.expire)
	if err == nil {
		return &out, nil
	}
	if model.IsNotFound(err) {
		return nil, nil
	}
	return nil, err
}

// FindByID 按主键查询角色及菜单；通过 SetSql 读缓存，未命中则查库并回写。
// 缓存不可用时返回系统错误，不打穿数据库。不存在时返回 nil, nil。
func (d *Dao) FindByID(ctx context.Context, id int64) (*roleDto.RoleDto, error) {
	key := d.cacheKey + system.CallerName() + ":" + strconv.FormatInt(id, 10)

	var out roleDto.RoleDto
	err := d.rdb.SetSql(ctx, key, &out, func(ctx context.Context) (any, error) {
		r, err := d.client.Role.Get(ctx, id)
		if err != nil {
			return nil, err
		}

		menus, err := d.menusByRoleIDs(ctx, []int64{id})
		if err != nil {
			return nil, err
		}

		menuDtos := make([]menuDto.MenuDto, 0, len(menus))
		for _, m := range menus {
			menuDtos = append(menuDtos, menuMapper.MenuConverDto(m))
		}
		dtoOut := roleMapper.RoleConverDto(r, menuDtos)
		return &dtoOut, nil
	}, d.expire)
	if err == nil {
		return &out, nil
	}
	if model.IsNotFound(err) {
		return nil, nil
	}
	return nil, err
}

// FindByUserID 按用户 ID 查询其全部角色。
func (d *Dao) FindByUserID(ctx context.Context, userID int64) ([]*model.Role, error) {
	links, err := d.client.UserRole.Query().Where(userRoleModel.UserIDEQ(userID)).All(ctx)
	if err != nil {
		return nil, err
	}
	roleIDs := make([]int64, 0, len(links))
	seen := make(map[int64]struct{}, len(links))
	for _, link := range links {
		if _, ok := seen[link.RoleID]; ok {
			continue
		}
		seen[link.RoleID] = struct{}{}
		roleIDs = append(roleIDs, link.RoleID)
	}
	if len(roleIDs) == 0 {
		return []*model.Role{}, nil
	}
	return d.client.Role.Query().Where(roleModel.IDIn(roleIDs...)).All(ctx)
}

// Page 先按角色分页，再按角色 ID 查菜单关联，最后按菜单 ID 查菜单。
func (d *Dao) Page(ctx context.Context, pageReq *role.RolePageRequest) ([]roleDto.RoleDto, int, error) {
	q := d.applyRolePageFilter(d.client.Role.Query(), pageReq.Input)
	total, err := q.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []roleDto.RoleDto{}, 0, nil
	}
	roles, err := q.
		Order(roleModel.ByCreatedAt(sql.OrderDesc()), roleModel.ByID(sql.OrderDesc())).
		Limit(pageReq.Size).
		Offset(pageReq.Offset()).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	if len(roles) == 0 {
		return []roleDto.RoleDto{}, total, nil
	}

	roleIDs := make([]int64, len(roles))
	for i, r := range roles {
		roleIDs[i] = r.ID
	}
	menus, err := d.menusByRoleIDs(ctx, roleIDs)
	if err != nil {
		return nil, 0, err
	}
	menuByID := make(map[int64]*model.Menu, len(menus))
	for _, m := range menus {
		menuByID[m.ID] = m
	}
	links, err := d.client.RoleMenu.Query().Where(roleMenuModel.RoleIDIn(roleIDs...)).All(ctx)
	if err != nil {
		return nil, 0, err
	}
	byRole := make(map[int64][]int64, len(roles))
	for _, link := range links {
		byRole[link.RoleID] = append(byRole[link.RoleID], link.MenuID)
	}

	items := make([]roleDto.RoleDto, 0, len(roles))
	for _, r := range roles {
		menuIDs := append([]int64(nil), byRole[r.ID]...)
		sort.Slice(menuIDs, func(i, j int) bool {
			left, right := menuByID[menuIDs[i]], menuByID[menuIDs[j]]
			if left == nil || right == nil {
				return left != nil
			}
			if left.Sort != right.Sort {
				return left.Sort < right.Sort
			}
			return left.ID < right.ID
		})
		roleMenus := make([]menuDto.MenuDto, 0, len(menuIDs))
		for _, menuID := range menuIDs {
			m := menuByID[menuID]
			if m == nil {
				continue
			}
			roleMenus = append(roleMenus, menuMapper.MenuConverDto(m))
		}
		items = append(items, roleMapper.RoleConverDto(r, roleMenus))
	}
	return items, total, nil
}

func (d *Dao) applyRolePageFilter(q *model.RoleQuery, input *role.RolePageQuery) *model.RoleQuery {
	if input == nil {
		return q
	}
	if input.Name != "" {
		q = q.Where(roleModel.NameContains(input.Name))
	}
	if input.Code != "" {
		q = q.Where(roleModel.CodeContains(input.Code))
	}
	if input.Status != nil {
		q = q.Where(roleModel.StatusEQ(*input.Status))
	}
	return q
}

func (d *Dao) menusByRoleIDs(ctx context.Context, roleIDs []int64) ([]*model.Menu, error) {
	if len(roleIDs) == 0 {
		return []*model.Menu{}, nil
	}
	links, err := d.client.RoleMenu.Query().Where(roleMenuModel.RoleIDIn(roleIDs...)).All(ctx)
	if err != nil {
		return nil, err
	}
	menuIDs := make([]int64, 0, len(links))
	seen := make(map[int64]struct{}, len(links))
	for _, link := range links {
		if _, ok := seen[link.MenuID]; ok {
			continue
		}
		seen[link.MenuID] = struct{}{}
		menuIDs = append(menuIDs, link.MenuID)
	}
	if len(menuIDs) == 0 {
		return []*model.Menu{}, nil
	}
	return d.client.Menu.Query().Where(menuModel.IDIn(menuIDs...)).All(ctx)
}

// Selector 查询启用中的角色，返回 value 与 label。
func (d *Dao) Selector(ctx context.Context) ([]resp.Option[string], error) {
	rows, err := d.client.Role.Query().
		Where(roleModel.StatusEQ(enum.StatusEnabled)).
		Order(roleModel.ByCreatedAt(sql.OrderDesc())).
		Select(roleModel.FieldID, roleModel.FieldName).
		All(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]resp.Option[string], 0, len(rows))
	for _, row := range rows {
		items = append(items, resp.Option[string]{
			Value: strconv.FormatInt(row.ID, 10),
			Label: row.Name,
		})
	}
	return items, nil
}

// DelCache 删除本表全部 SQL 缓存。缓存未启用时为空操作。
func (d *Dao) DelCache(ctx context.Context) (int64, error) {
	n, err := d.rdb.DelByPrefix(ctx, d.cacheKey)
	if err != nil {
		if errors.Is(err, client.ErrNotReady) {
			return 0, nil
		}
		return 0, err
	}
	return n, nil
}

// DelCacheByID 删除指定角色 ID 的 SQL 缓存。缓存未启用时为空操作。
func (d *Dao) DelCacheByID(ctx context.Context, id int64) (int64, error) {
	return d.delCacheBySuffix(ctx, strconv.FormatInt(id, 10))
}

// DelCacheByCode 删除指定角色编码的 SQL 缓存。缓存未启用时为空操作。
func (d *Dao) DelCacheByCode(ctx context.Context, code string) (int64, error) {
	return d.delCacheBySuffix(ctx, code)
}

func (d *Dao) delCacheBySuffix(ctx context.Context, suffix string) (int64, error) {
	n, err := d.rdb.DelByPrefix(ctx, d.cacheKey+"*:"+suffix)
	if err != nil {
		if errors.Is(err, client.ErrNotReady) {
			return 0, nil
		}
		return 0, err
	}
	return n, nil
}
