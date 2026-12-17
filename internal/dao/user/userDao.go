package user

import (
	"context"
	"errors"
	"sort"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/mzjianlu/go-backstage-template/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/dto"
	userMapper "github.com/mzjianlu/go-backstage-template/internal/mapper/user"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	menuModel "github.com/mzjianlu/go-backstage-template/internal/model/menu"
	permissionModel "github.com/mzjianlu/go-backstage-template/internal/model/permission"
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

		links, err := d.client.UserRole.Query().
			Where(userRoleModel.UserIDEQ(id)).
			All(ctx)
		if err != nil {
			return nil, err
		}
		roles, err := d.rolesByIDs(ctx, roleIDsOf(links))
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

// Page 先按用户分页，再按用户 ID 查角色关联，最后按角色 ID 查角色。
func (d *Dao) Page(ctx context.Context, pageReq *user.UserPageRequest) ([]dto.UserDto, int, error) {
	q, empty, err := d.applyUserPageFilter(ctx, d.client.User.Query(), pageReq.Input)
	if err != nil {
		return nil, 0, err
	}
	if empty {
		return []dto.UserDto{}, 0, nil
	}
	total, err := q.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []dto.UserDto{}, 0, nil
	}
	users, err := q.
		Order(userModel.ByCreatedAt(sql.OrderDesc()), userModel.ByID(sql.OrderDesc())).
		Limit(pageReq.Size).
		Offset(pageReq.Offset()).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	if len(users) == 0 {
		return []dto.UserDto{}, total, nil
	}

	userIDs := make([]int64, len(users))
	for i, u := range users {
		userIDs[i] = u.ID
	}
	links, err := d.client.UserRole.Query().Where(userRoleModel.UserIDIn(userIDs...)).All(ctx)
	if err != nil {
		return nil, 0, err
	}
	byUser := make(map[int64][]int64, len(users))
	roleIDs := make([]int64, 0, len(links))
	seenRole := make(map[int64]struct{}, len(links))
	for _, link := range links {
		byUser[link.UserID] = append(byUser[link.UserID], link.RoleID)
		if _, ok := seenRole[link.RoleID]; ok {
			continue
		}
		seenRole[link.RoleID] = struct{}{}
		roleIDs = append(roleIDs, link.RoleID)
	}
	roles, err := d.rolesByIDs(ctx, roleIDs)
	if err != nil {
		return nil, 0, err
	}
	roleByID := make(map[int64]*model.Role, len(roles))
	for _, role := range roles {
		roleByID[role.ID] = role
	}

	items := make([]dto.UserDto, 0, len(users))
	for _, u := range users {
		relIDs := append([]int64(nil), byUser[u.ID]...)
		sort.Slice(relIDs, func(i, j int) bool { return relIDs[i] < relIDs[j] })
		codes := make([]string, 0, len(relIDs))
		roleIDStrs := make([]string, 0, len(relIDs))
		for _, roleID := range relIDs {
			role := roleByID[roleID]
			if role == nil {
				continue
			}
			codes = append(codes, role.Code)
			roleIDStrs = append(roleIDStrs, typeconv.FormatInt64(role.ID))
		}
		items = append(items, userMapper.UserConverDto(u, codes, roleIDStrs, nil, nil))
	}
	return items, total, nil
}

func (d *Dao) applyUserPageFilter(ctx context.Context, q *model.UserQuery, input *user.UserPageQuery) (*model.UserQuery, bool, error) {
	if input == nil {
		return q, false, nil
	}
	if input.Nickname != "" {
		q = q.Where(userModel.NicknameContains(input.Nickname))
	}
	if input.Phone != "" {
		q = q.Where(userModel.PhoneContains(input.Phone))
	}
	if input.Status != nil {
		q = q.Where(userModel.StatusEQ(*input.Status))
	}
	if len(input.Roles) == 0 {
		return q, false, nil
	}
	roleIDs := make([]int64, len(input.Roles))
	for i, s := range input.Roles {
		roleIDs[i] = typeconv.ParseInt64(s)
	}
	links, err := d.client.UserRole.Query().Where(userRoleModel.RoleIDIn(roleIDs...)).All(ctx)
	if err != nil {
		return nil, false, err
	}
	userIDs := userIDsOf(links)
	if len(userIDs) == 0 {
		return q, true, nil
	}
	return q.Where(userModel.IDIn(userIDs...)), false, nil
}

func (d *Dao) rolesByIDs(ctx context.Context, ids []int64) ([]*model.Role, error) {
	if len(ids) == 0 {
		return []*model.Role{}, nil
	}
	return d.client.Role.Query().Where(roleModel.IDIn(ids...)).All(ctx)
}

func roleIDsOf(links []*model.UserRole) []int64 {
	ids := make([]int64, 0, len(links))
	seen := make(map[int64]struct{}, len(links))
	for _, link := range links {
		if _, ok := seen[link.RoleID]; ok {
			continue
		}
		seen[link.RoleID] = struct{}{}
		ids = append(ids, link.RoleID)
	}
	return ids
}

func userIDsOf(links []*model.UserRole) []int64 {
	ids := make([]int64, 0, len(links))
	seen := make(map[int64]struct{}, len(links))
	for _, link := range links {
		if _, ok := seen[link.UserID]; ok {
			continue
		}
		seen[link.UserID] = struct{}{}
		ids = append(ids, link.UserID)
	}
	return ids
}

// userMenus 汇总用户全部角色的菜单，按 ID 去重后返回扁平列表。
func (d *Dao) userMenus(ctx context.Context, roleIDs []int64) ([]dto.UserMenuDto, error) {
	if len(roleIDs) == 0 {
		return []dto.UserMenuDto{}, nil
	}
	links, err := d.client.RoleMenu.Query().Where(roleMenuModel.RoleIDIn(roleIDs...)).All(ctx)
	if err != nil {
		return nil, err
	}
	menuIDs := menuIDsOf(links)
	if len(menuIDs) == 0 {
		return []dto.UserMenuDto{}, nil
	}
	menus, err := d.client.Menu.Query().
		Where(menuModel.IDIn(menuIDs...), menuModel.StatusEQ(enum.StatusEnabled)).
		Order(menuModel.BySort()).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return userMapper.UserMenusFromModels(menus), nil
}

func menuIDsOf(links []*model.RoleMenu) []int64 {
	ids := make([]int64, 0, len(links))
	seen := make(map[int64]struct{}, len(links))
	for _, link := range links {
		if _, ok := seen[link.MenuID]; ok {
			continue
		}
		seen[link.MenuID] = struct{}{}
		ids = append(ids, link.MenuID)
	}
	return ids
}

// userPermissionCodes 汇总用户全部角色的启用权限编码，去重后返回。
func (d *Dao) userPermissionCodes(ctx context.Context, roleIDs []int64) ([]string, error) {
	if len(roleIDs) == 0 {
		return []string{}, nil
	}
	links, err := d.client.RolePermission.Query().Where(rolePermissionModel.RoleIDIn(roleIDs...)).All(ctx)
	if err != nil {
		return nil, err
	}
	if len(links) == 0 {
		return []string{}, nil
	}
	linkedRoleIDs := make([]int64, 0, len(links))
	permIDs := make([]int64, 0, len(links))
	seenRole := make(map[int64]struct{}, len(links))
	seenPerm := make(map[int64]struct{}, len(links))
	for _, link := range links {
		if _, ok := seenRole[link.RoleID]; !ok {
			seenRole[link.RoleID] = struct{}{}
			linkedRoleIDs = append(linkedRoleIDs, link.RoleID)
		}
		if _, ok := seenPerm[link.PermissionID]; !ok {
			seenPerm[link.PermissionID] = struct{}{}
			permIDs = append(permIDs, link.PermissionID)
		}
	}
	roles, err := d.rolesByIDs(ctx, linkedRoleIDs)
	if err != nil {
		return nil, err
	}
	perms, err := d.client.Permission.Query().Where(permissionModel.IDIn(permIDs...)).All(ctx)
	if err != nil {
		return nil, err
	}
	roleByID := make(map[int64]*model.Role, len(roles))
	for _, role := range roles {
		roleByID[role.ID] = role
	}
	permByID := make(map[int64]*model.Permission, len(perms))
	for _, perm := range perms {
		permByID[perm.ID] = perm
	}

	out := make([]string, 0)
	seen := make(map[string]struct{})
	for _, link := range links {
		role := roleByID[link.RoleID]
		perm := permByID[link.PermissionID]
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
