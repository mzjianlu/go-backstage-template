package role

import (
	"context"
	"errors"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/mzjianlu/go-backstage-template/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/dao/operate"
	"github.com/mzjianlu/go-backstage-template/internal/dto"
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
	"github.com/mzjianlu/gokit/convert/typeconv"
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
func (d *Dao) Create(ctx context.Context, tx *model.Tx, r *model.Role) (*dto.RoleDto, error) {
	builder := d.db(tx).Role.Create().
		SetID(r.ID).
		SetName(r.Name).
		SetCode(r.Code).
		SetStatus(enum.StatusEnabled)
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
func (d *Dao) FindByCode(ctx context.Context, code string) (*dto.RoleDto, error) {
	key := d.cacheKey + system.CallerName() + ":" + code

	var out dto.RoleDto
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
func (d *Dao) FindByID(ctx context.Context, id int64) (*dto.RoleDto, error) {
	key := d.cacheKey + system.CallerName() + ":" + typeconv.FormatInt64(id)

	var out dto.RoleDto
	err := d.rdb.SetSql(ctx, key, &out, func(ctx context.Context) (any, error) {
		r, err := d.client.Role.Get(ctx, id)
		if err != nil {
			return nil, err
		}

		menus, err := d.client.RoleMenu.Query().
			Where(roleMenuModel.RoleIDEQ(id)).
			QueryMenu().
			Order(menuModel.BySort()).
			All(ctx)
		if err != nil {
			return nil, err
		}

		menuDtos := make([]dto.MenuDto, 0, len(menus))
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
	return d.client.UserRole.Query().
		Where(userRoleModel.UserIDEQ(userID)).
		QueryRole().
		All(ctx)
}

// Page 子查询按角色分页，再 left join 菜单。LIMIT 作用在角色上，一个角色的多个菜单不会把页拆散。
func (d *Dao) Page(ctx context.Context, pageReq *role.RolePageRequest) ([]dto.RoleDto, int, error) {
	total, err := d.countRoles(ctx, pageReq.Input)
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []dto.RoleDto{}, 0, nil
	}

	rows, err := d.queryRolePage(ctx, pageReq)
	if err != nil {
		return nil, 0, err
	}

	items := make([]dto.RoleDto, 0, len(rows))
	var current *model.Role
	var menus []dto.MenuDto
	flush := func() {
		if current == nil {
			return
		}
		items = append(items, roleMapper.RoleConverDto(current, menus))
	}
	for _, row := range rows {
		if current == nil || current.ID != row.ID {
			flush()
			current = &model.Role{
				ID:          row.ID,
				Name:        row.Name,
				Code:        row.Code,
				Description: row.Description,
				Status:      enum.Status(row.Status),
				CreatedAt:   row.CreatedAt,
			}
			menus = nil
		}
		if row.MenuID == 0 {
			continue
		}
		menus = append(menus, menuMapper.MenuConverDto(&model.Menu{
			ID:       row.MenuID,
			ParentID: row.ParentID,
			Name:     row.MenuName,
			Type:     enum.MenuType(row.Type),
			Path:     row.Path,
			Sort:     int(row.Sort),
		}))
	}
	flush()
	return items, total, nil
}

func (d *Dao) countRoles(ctx context.Context, input *role.RolePageQuery) (int, error) {
	r, pred := d.rolePageFilter(input)
	selector := sql.Dialect(d.client.Dialect()).
		Select(sql.As(sql.Count("*"), "n")).
		From(r)
	if pred != nil {
		selector.Where(pred)
	}
	rows, err := operate.SQL[struct {
		N int `sql:"n"`
	}](ctx, d.client, selector)
	if err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, nil
	}
	return rows[0].N, nil
}

func (d *Dao) queryRolePage(ctx context.Context, pageReq *role.RolePageRequest) ([]rolePageRow, error) {
	r, pred := d.rolePageFilter(pageReq.Input)
	page := sql.Dialect(d.client.Dialect()).
		Select(
			r.C(roleModel.FieldID),
			r.C(roleModel.FieldName),
			r.C(roleModel.FieldCode),
			r.C(roleModel.FieldDescription),
			r.C(roleModel.FieldStatus),
			r.C(roleModel.FieldCreatedAt),
		).
		From(r)
	if pred != nil {
		page.Where(pred)
	}
	page.OrderBy(sql.Desc(r.C(roleModel.FieldCreatedAt)), sql.Desc(r.C(roleModel.FieldID))).
		Limit(pageReq.Size).
		Offset(pageReq.Offset()).
		As("page")

	// 先取别名。LeftJoin 会给未命名的表自动编号，SELECT 若仍写原表名，PostgreSQL 会拒绝引用。
	rm := sql.Table(roleMenuModel.Table).As("rm")
	rm.SetDialect(d.client.Dialect())
	menu := sql.Table(menuModel.Table).As("menu")
	menu.SetDialect(d.client.Dialect())
	selector := sql.Dialect(d.client.Dialect()).
		Select(
			page.C(roleModel.FieldID),
			page.C(roleModel.FieldName),
			page.C(roleModel.FieldCode),
			page.C(roleModel.FieldDescription),
			page.C(roleModel.FieldStatus),
			page.C(roleModel.FieldCreatedAt),
			sql.As(menu.C(menuModel.FieldID), "menu_id"),
			sql.As(menu.C(menuModel.FieldParentID), "parent_id"),
			sql.As(menu.C(menuModel.FieldName), "menu_name"),
			sql.As(menu.C(menuModel.FieldType), "type"),
			sql.As(menu.C(menuModel.FieldPath), "path"),
			sql.As(menu.C(menuModel.FieldSort), "sort"),
		).
		From(page).
		LeftJoin(rm).On(page.C(roleModel.FieldID), rm.C(roleMenuModel.FieldRoleID)).
		LeftJoin(menu).On(rm.C(roleMenuModel.FieldMenuID), menu.C(menuModel.FieldID)).
		OrderBy(
			sql.Desc(page.C(roleModel.FieldCreatedAt)),
			sql.Desc(page.C(roleModel.FieldID)),
			menu.C(menuModel.FieldSort),
			menu.C(menuModel.FieldID),
		)
	return operate.SQL[rolePageRow](ctx, d.client, selector)
}

func (d *Dao) rolePageFilter(input *role.RolePageQuery) (*sql.SelectTable, *sql.Predicate) {
	r := sql.Table(roleModel.Table)
	r.SetDialect(d.client.Dialect())
	if input == nil {
		return r, nil
	}
	var preds []*sql.Predicate
	if input.Name != "" {
		preds = append(preds, sql.Contains(r.C(roleModel.FieldName), input.Name))
	}
	if input.Code != "" {
		preds = append(preds, sql.Contains(r.C(roleModel.FieldCode), input.Code))
	}
	if input.Status != nil {
		preds = append(preds, sql.EQ(r.C(roleModel.FieldStatus), *input.Status))
	}
	switch len(preds) {
	case 0:
		return r, nil
	case 1:
		return r, preds[0]
	default:
		return r, sql.And(preds...)
	}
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
			Value: typeconv.FormatInt64(row.ID),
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
	return d.delCacheBySuffix(ctx, typeconv.FormatInt64(id))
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
