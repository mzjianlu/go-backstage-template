package menu

import (
	"context"
	"errors"
	"time"

	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	menuDto "github.com/mzjianlu/go-backstage-template/internal/dto/menu"
	menuMapper "github.com/mzjianlu/go-backstage-template/internal/mapper/menu"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	menuModel "github.com/mzjianlu/go-backstage-template/internal/model/menu"
	roleMenuModel "github.com/mzjianlu/go-backstage-template/internal/model/rolemenu"
	"github.com/mzjianlu/go-redis/client"
	"github.com/mzjianlu/gokit/system"
)

// Dao 菜单表数据访问。
type Dao struct {
	client   *model.Client
	rdb      *client.Cache
	cacheKey string
	expire   time.Duration
}

// New 创建菜单 Dao。
func New(client *model.Client, rdb *client.Cache, keyPrefix string) *Dao {
	return &Dao{
		client:   client,
		rdb:      rdb,
		cacheKey: keyPrefix + "Menu:",
		expire:   time.Hour,
	}
}

// CountByIDs 按主键统计存在的菜单数量。
func (d *Dao) CountByIDs(ctx context.Context, ids []int64) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	return d.client.Menu.Query().Where(menuModel.IDIn(ids...)).Count(ctx)
}

// FindByIDs 按主键批量查询菜单。
func (d *Dao) FindByIDs(ctx context.Context, ids []int64) ([]*model.Menu, error) {
	if len(ids) == 0 {
		return []*model.Menu{}, nil
	}
	return d.client.Menu.Query().Where(menuModel.IDIn(ids...)).All(ctx)
}

// FindByRoleID 按角色 ID 查询关联菜单，按 sort 升序。
func (d *Dao) FindByRoleID(ctx context.Context, roleID int64) ([]*model.Menu, error) {
	links, err := d.client.RoleMenu.Query().Where(roleMenuModel.RoleIDEQ(roleID)).All(ctx)
	if err != nil {
		return nil, err
	}
	if len(links) == 0 {
		return []*model.Menu{}, nil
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
	return d.client.Menu.Query().
		Where(menuModel.IDIn(menuIDs...)).
		Order(menuModel.BySort()).
		All(ctx)
}

// GetTree 查询全部启用菜单并组装为树；通过 SetSql 读缓存，未命中则查库并回写。
// 缓存不可用时返回系统错误，不打穿数据库。
func (d *Dao) GetTree(ctx context.Context) ([]menuDto.MenuDto, error) {
	key := d.cacheKey + system.CallerName()

	var out []menuDto.MenuDto
	err := d.rdb.SetSql(ctx, key, &out, func(ctx context.Context) (any, error) {
		menus, err := d.client.Menu.Query().
			Where(menuModel.StatusEQ(enum.StatusEnabled)).
			Order(menuModel.BySort()).
			All(ctx)
		if err != nil {
			return nil, err
		}
		return menuMapper.MenuTreeFromModels(menus), nil
	}, d.expire)
	if err != nil {
		return nil, err
	}
	if out == nil {
		out = []menuDto.MenuDto{}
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
