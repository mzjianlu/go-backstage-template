package user

import (
	"context"
	"errors"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/mzjianlu/go-backstage-template/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/dao/operate"
	"github.com/mzjianlu/go-backstage-template/internal/dto"
	userMapper "github.com/mzjianlu/go-backstage-template/internal/mapper/user"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	menuModel "github.com/mzjianlu/go-backstage-template/internal/model/menu"
	roleModel "github.com/mzjianlu/go-backstage-template/internal/model/role"
	roleMenuModel "github.com/mzjianlu/go-backstage-template/internal/model/rolemenu"
	rolePermissionModel "github.com/mzjianlu/go-backstage-template/internal/model/rolepermission"
	userModel "github.com/mzjianlu/go-backstage-template/internal/model/user"
	userRoleModel "github.com/mzjianlu/go-backstage-template/internal/model/userrole"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/user"
	"github.com/mzjianlu/go-redis/client"
	"github.com/mzjianlu/gokit/convert/typeconv"
	"github.com/mzjianlu/gokit/system"
)

// Dao 用户表数据访问。
type Dao struct {
	client   *model.Client
	rdb      *client.Cache
	cacheKey string
	expire   time.Duration
}

// New 创建用户 Dao。
func New(client *model.Client, rdb *client.Cache, keyPrefix string) *Dao {
	return &Dao{
		client:   client,
		rdb:      rdb,
		cacheKey: keyPrefix + "User:",
		expire:   30 * time.Minute,
	}
}

func (d *Dao) db(tx *model.Tx) *model.Client {
	if tx != nil {
		return tx.Client()
	}
	return d.client
}

// Create 创建用户并写入角色关联。状态固定为启用，创始人标记取自行数据。tx 为空时直接使用 client。
func (d *Dao) Create(ctx context.Context, tx *model.Tx, u *model.User, roleIDs, assocIDs []int64) error {
	c := d.db(tx)
	if _, err := c.User.Create().
		SetID(u.ID).
		SetPhone(u.Phone).
		SetNickname(u.Nickname).
		SetPassword(u.Password).
		SetStatus(enum.StatusEnabled).
		SetFounder(u.Founder).
		Save(ctx); err != nil {
		return err
	}
	if len(roleIDs) == 0 {
		return nil
	}
	builders := make([]*model.UserRoleCreate, 0, len(roleIDs))
	for i, roleID := range roleIDs {
		builders = append(builders, c.UserRole.Create().
			SetID(assocIDs[i]).
			SetUserID(u.ID).
			SetRoleID(roleID))
	}
	return c.UserRole.CreateBulk(builders...).Exec(ctx)
}

// Delete 按主键删除单个用户及其角色关联。tx 为空时直接使用 client。
func (d *Dao) Delete(ctx context.Context, tx *model.Tx, id int64) error {
	c := d.db(tx)
	if _, err := c.UserRole.Delete().Where(userRoleModel.UserIDEQ(id)).Exec(ctx); err != nil {
		return err
	}
	_, err := c.User.Delete().Where(userModel.ID(id)).Exec(ctx)
	return err
}

// BulkDelete 按主键列表删除用户及其角色关联。tx 为空时直接使用 client。
func (d *Dao) BulkDelete(ctx context.Context, tx *model.Tx, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	c := d.db(tx)
	if _, err := c.UserRole.Delete().Where(userRoleModel.UserIDIn(ids...)).Exec(ctx); err != nil {
		return err
	}
	_, err := c.User.Delete().Where(userModel.IDIn(ids...)).Exec(ctx)
	return err
}

// Update 更新用户昵称、手机号并覆盖角色关联。头像沿用传入的 extra。tx 为空时直接使用 client。
func (d *Dao) Update(ctx context.Context, tx *model.Tx, u *model.User, roleIDs, assocIDs []int64) error {
	c := d.db(tx)
	if err := c.User.UpdateOneID(u.ID).
		SetNickname(u.Nickname).
		SetPhone(u.Phone).
		SetExtra(u.Extra).
		Exec(ctx); err != nil {
		return err
	}
	if _, err := c.UserRole.Delete().Where(userRoleModel.UserIDEQ(u.ID)).Exec(ctx); err != nil {
		return err
	}
	if len(roleIDs) == 0 {
		return nil
	}
	builders := make([]*model.UserRoleCreate, 0, len(roleIDs))
	for i, roleID := range roleIDs {
		builders = append(builders, c.UserRole.Create().
			SetID(assocIDs[i]).
			SetUserID(u.ID).
			SetRoleID(roleID))
	}
	return c.UserRole.CreateBulk(builders...).Exec(ctx)
}

// UpdatePassword 更新当前用户密码。tx 为空时直接使用 client。
func (d *Dao) UpdatePassword(ctx context.Context, tx *model.Tx, id int64, password string) error {
	return d.db(tx).User.UpdateOneID(id).SetPassword(password).Exec(ctx)
}

// UpdateAvatar 更新用户头像访问路径，保留其他信息里的其余字段。tx 为空时直接使用 client。
func (d *Dao) UpdateAvatar(ctx context.Context, tx *model.Tx, id int64, avatar string) error {
	c := d.db(tx)
	u, err := c.User.Get(ctx, id)
	if err != nil {
		return err
	}
	extra := u.Extra
	extra.Avatar = avatar
	return c.User.UpdateOneID(id).SetExtra(extra).Exec(ctx)
}

// FindFounder 查询创始人用户；不存在时返回 nil, nil。
func (d *Dao) FindFounder(ctx context.Context) (*model.User, error) {
	u, err := d.client.User.Query().Where(userModel.FounderEQ(enum.FounderYes)).First(ctx)
	if err != nil {
		if model.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return u, nil
}

// FindEntityByID 按主键查询用户实体，包含密码；不存在时返回 nil, nil。
func (d *Dao) FindEntityByID(ctx context.Context, id int64) (*model.User, error) {
	u, err := d.client.User.Get(ctx, id)
	if err != nil {
		if model.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return u, nil
}

// SwitchStatus 按主键更新用户状态。tx 为空时直接使用 client。
func (d *Dao) SwitchStatus(ctx context.Context, tx *model.Tx, id int64, status enum.Status) error {
	return d.db(tx).User.UpdateOneID(id).SetStatus(status).Exec(ctx)
}

// FindByID 按主键查询用户及角色；通过 SetSql 读缓存，未命中则查库并回写。
// 缓存不可用时返回系统错误，不打穿数据库。不存在时返回 nil, nil。
func (d *Dao) FindByID(ctx context.Context, id int64) (*dto.UserDto, error) {
	key := d.cacheKey + system.CallerName() + ":" + typeconv.FormatInt64(id)

	var out dto.UserDto
	err := d.rdb.SetSql(ctx, key, &out, func(ctx context.Context) (any, error) {
		u, err := d.client.User.Get(ctx, id)
		if err != nil {
			return nil, err
		}

		roles, err := d.client.UserRole.Query().
			Where(userRoleModel.UserIDEQ(id)).
			QueryRole().
			All(ctx)
		if err != nil {
			return nil, err
		}

		roleCodes := make([]string, 0, len(roles))
		roleIDs := make([]int64, 0, len(roles))
		roleIDStrs := make([]string, 0, len(roles))
		for _, r := range roles {
			roleIDStrs = append(roleIDStrs, typeconv.FormatInt64(r.ID))
			if r.Status != enum.StatusEnabled {
				continue
			}
			roleCodes = append(roleCodes, r.Code)
			roleIDs = append(roleIDs, r.ID)
		}
		menus, err := d.userMenus(ctx, roleIDs)
		if err != nil {
			return nil, err
		}
		codes, err := d.userPermissionCodes(ctx, roleIDs)
		if err != nil {
			return nil, err
		}
		dtoOut := userMapper.UserConverDto(u, roleCodes, roleIDStrs, menus, codes)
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

// FindByPhone 按手机号查询唯一用户；不存在时返回 nil, nil。
func (d *Dao) FindByPhone(ctx context.Context, phone string) (*model.User, error) {
	u, err := d.client.User.Query().
		Where(userModel.PhoneEQ(phone)).
		Only(ctx)
	if err != nil {
		if model.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return u, nil
}

// Page 子查询按用户分页，再 left join 角色。LIMIT 作用在用户上，一个用户的多个角色不会把页拆散。
func (d *Dao) Page(ctx context.Context, pageReq *user.UserPageRequest) ([]dto.UserDto, int, error) {
	total, err := d.countUsers(ctx, pageReq.Input)
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []dto.UserDto{}, 0, nil
	}

	rows, err := d.queryUserPage(ctx, pageReq)
	if err != nil {
		return nil, 0, err
	}

	items := make([]dto.UserDto, 0, len(rows))
	var current *model.User
	var codes, roleIDs []string
	flush := func() {
		if current == nil {
			return
		}
		items = append(items, userMapper.UserConverDto(current, codes, roleIDs, nil, nil))
	}
	for _, row := range rows {
		if current == nil || current.ID != row.ID {
			flush()
			current = &model.User{
				ID:        row.ID,
				Nickname:  row.Nickname,
				Extra:     row.Extra,
				Phone:     row.Phone,
				Status:    enum.Status(row.Status),
				Founder:   enum.Founder(row.Founder),
				CreatedAt: row.CreatedAt,
			}
			codes, roleIDs = nil, nil
		}
		if row.RoleID == 0 {
			continue
		}
		codes = append(codes, row.RoleCode)
		roleIDs = append(roleIDs, typeconv.FormatInt64(row.RoleID))
	}
	flush()
	return items, total, nil
}

func (d *Dao) countUsers(ctx context.Context, input *user.UserPageQuery) (int, error) {
	u, pred := d.userPageFilter(input)
	selector := sql.Dialect(d.client.Dialect()).
		Select(sql.As(sql.Count("*"), "n")).
		From(u)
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

func (d *Dao) queryUserPage(ctx context.Context, pageReq *user.UserPageRequest) ([]userPageRow, error) {
	u, pred := d.userPageFilter(pageReq.Input)
	page := sql.Dialect(d.client.Dialect()).
		Select(
			u.C(userModel.FieldID),
			u.C(userModel.FieldNickname),
			u.C(userModel.FieldExtra),
			u.C(userModel.FieldPhone),
			u.C(userModel.FieldStatus),
			u.C(userModel.FieldFounder),
			u.C(userModel.FieldCreatedAt),
		).
		From(u)
	if pred != nil {
		page.Where(pred)
	}
	page.OrderBy(sql.Desc(u.C(userModel.FieldCreatedAt)), sql.Desc(u.C(userModel.FieldID))).
		Limit(pageReq.Size).
		Offset(pageReq.Offset()).
		As("page")

	// 先取别名。LeftJoin 会给未命名的表自动编号，SELECT 若仍写原表名，PostgreSQL 会拒绝引用。
	ur := sql.Table(userRoleModel.Table).As("ur")
	ur.SetDialect(d.client.Dialect())
	role := sql.Table(roleModel.Table).As("role")
	role.SetDialect(d.client.Dialect())
	selector := sql.Dialect(d.client.Dialect()).
		Select(
			page.C(userModel.FieldID),
			page.C(userModel.FieldNickname),
			page.C(userModel.FieldExtra),
			page.C(userModel.FieldPhone),
			page.C(userModel.FieldStatus),
			page.C(userModel.FieldFounder),
			page.C(userModel.FieldCreatedAt),
			sql.As(role.C(roleModel.FieldID), "role_id"),
			sql.As(role.C(roleModel.FieldCode), "role_code"),
		).
		From(page).
		LeftJoin(ur).On(page.C(userModel.FieldID), ur.C(userRoleModel.FieldUserID)).
		LeftJoin(role).On(ur.C(userRoleModel.FieldRoleID), role.C(roleModel.FieldID)).
		OrderBy(sql.Desc(page.C(userModel.FieldCreatedAt)), sql.Desc(page.C(userModel.FieldID)), role.C(roleModel.FieldID))
	return operate.SQL[userPageRow](ctx, d.client, selector)
}

func (d *Dao) userPageFilter(input *user.UserPageQuery) (*sql.SelectTable, *sql.Predicate) {
	u := sql.Table(userModel.Table)
	u.SetDialect(d.client.Dialect())
	if input == nil {
		return u, nil
	}
	var preds []*sql.Predicate
	if input.Nickname != "" {
		preds = append(preds, sql.Contains(u.C(userModel.FieldNickname), input.Nickname))
	}
	if input.Phone != "" {
		preds = append(preds, sql.Contains(u.C(userModel.FieldPhone), input.Phone))
	}
	if len(input.Roles) > 0 {
		args := make([]any, len(input.Roles))
		for i, s := range input.Roles {
			args[i] = typeconv.ParseInt64(s)
		}
		ur := sql.Table(userRoleModel.Table)
		ur.SetDialect(d.client.Dialect())
		matched := sql.Dialect(d.client.Dialect()).
			Select(ur.C(userRoleModel.FieldUserID)).
			From(ur).
			Where(sql.In(ur.C(userRoleModel.FieldRoleID), args...))
		preds = append(preds, sql.In(u.C(userModel.FieldID), matched))
	}
	if input.Status != nil {
		preds = append(preds, sql.EQ(u.C(userModel.FieldStatus), *input.Status))
	}
	switch len(preds) {
	case 0:
		return u, nil
	case 1:
		return u, preds[0]
	default:
		return u, sql.And(preds...)
	}
}

// userMenus 汇总用户全部角色的菜单，按 ID 去重后返回扁平列表。
func (d *Dao) userMenus(ctx context.Context, roleIDs []int64) ([]dto.UserMenuDto, error) {
	if len(roleIDs) == 0 {
		return []dto.UserMenuDto{}, nil
	}

	menus, err := d.client.RoleMenu.Query().
		Where(roleMenuModel.RoleIDIn(roleIDs...)).
		QueryMenu().
		Where(menuModel.StatusEQ(enum.StatusEnabled)).
		Order(menuModel.BySort()).
		All(ctx)
	if err != nil {
		return nil, err
	}

	seen := make(map[int64]struct{}, len(menus))
	uniq := make([]*model.Menu, 0, len(menus))
	for _, m := range menus {
		if m == nil {
			continue
		}
		if _, ok := seen[m.ID]; ok {
			continue
		}
		seen[m.ID] = struct{}{}
		uniq = append(uniq, m)
	}
	return userMapper.UserMenusFromModels(uniq), nil
}

// userPermissionCodes 汇总用户全部角色的启用权限编码，去重后返回。
func (d *Dao) userPermissionCodes(ctx context.Context, roleIDs []int64) ([]string, error) {
	if len(roleIDs) == 0 {
		return []string{}, nil
	}

	rps, err := d.client.RolePermission.Query().
		Where(rolePermissionModel.RoleIDIn(roleIDs...)).
		WithRole().
		WithPermission().
		All(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]string, 0)
	seen := make(map[string]struct{})
	for _, rp := range rps {
		role := rp.Edges.Role
		perm := rp.Edges.Permission
		if role == nil || perm == nil {
			continue
		}
		if role.Status != enum.StatusEnabled || perm.Status != enum.StatusEnabled {
			continue
		}
		if _, ok := seen[perm.Code]; ok {
			continue
		}
		seen[perm.Code] = struct{}{}
		out = append(out, perm.Code)
	}
	return out, nil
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

// DelCacheByID 删除指定用户 ID 的 SQL 缓存。缓存未启用时为空操作。
func (d *Dao) DelCacheByID(ctx context.Context, id int64) (int64, error) {
	n, err := d.rdb.DelByPrefix(ctx, d.cacheKey+"*:"+typeconv.FormatInt64(id))
	if err != nil {
		if errors.Is(err, client.ErrNotReady) {
			return 0, nil
		}
		return 0, err
	}
	return n, nil
}
