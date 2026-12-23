package menu

import (
	"strconv"

	menuDto "github.com/mzjianlu/go-backstage-template/internal/dto/menu"
	"github.com/mzjianlu/go-backstage-template/internal/model"
)

// MenuConverDto 将菜单 model 转为 MenuDto；m 为 nil 时返回零值。
func MenuConverDto(m *model.Menu) menuDto.MenuDto {
	if m == nil {
		return menuDto.MenuDto{}
	}
	return menuDto.MenuDto{
		ID:       strconv.FormatInt(m.ID, 10),
		ParentID: strconv.FormatInt(m.ParentID, 10),
		Name:     m.Name,
		Type:     m.Type,
		Path:     m.Path,
		Sort:     m.Sort,
		Children: []menuDto.MenuDto{},
	}
}

// MenuTreeFromModels 将扁平菜单列表按 parent_id 组装为树（根 parent_id=0）。
// 入参宜已按 sort 升序，同级顺序得以保留。
func MenuTreeFromModels(menus []*model.Menu) []menuDto.MenuDto {
	byParent := make(map[int64][]*model.Menu, len(menus))
	for _, m := range menus {
		if m == nil {
			continue
		}
		byParent[m.ParentID] = append(byParent[m.ParentID], m)
	}

	var build func(parentID int64) []menuDto.MenuDto
	build = func(parentID int64) []menuDto.MenuDto {
		items := byParent[parentID]
		out := make([]menuDto.MenuDto, 0, len(items))
		for _, m := range items {
			node := MenuConverDto(m)
			node.Children = build(m.ID)
			out = append(out, node)
		}
		return out
	}
	return build(0)
}
