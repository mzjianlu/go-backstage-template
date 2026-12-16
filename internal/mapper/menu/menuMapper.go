package menu

import (
	"github.com/mzjianlu/gokit/convert/typeconv"
	"github.com/mzjianlu/go-backstage-template/internal/dto"
	"github.com/mzjianlu/go-backstage-template/internal/model"
)

// MenuConverDto 将菜单 model 转为 MenuDto；m 为 nil 时返回零值。
func MenuConverDto(m *model.Menu) dto.MenuDto {
	if m == nil {
		return dto.MenuDto{}
	}
	return dto.MenuDto{
		ID:       typeconv.FormatInt64(m.ID),
		ParentID: typeconv.FormatInt64(m.ParentID),
		Name:     m.Name,
		Type:     m.Type,
		Path:     m.Path,
		Sort:     m.Sort,
		Children: []dto.MenuDto{},
	}
}

// MenuTreeFromModels 将扁平菜单列表按 parent_id 组装为树（根 parent_id=0）。
// 入参宜已按 sort 升序，同级顺序得以保留。
func MenuTreeFromModels(menus []*model.Menu) []dto.MenuDto {
	byParent := make(map[int64][]*model.Menu, len(menus))
	for _, m := range menus {
		if m == nil {
			continue
		}
		byParent[m.ParentID] = append(byParent[m.ParentID], m)
	}

	var build func(parentID int64) []dto.MenuDto
	build = func(parentID int64) []dto.MenuDto {
		items := byParent[parentID]
		out := make([]dto.MenuDto, 0, len(items))
		for _, m := range items {
			node := MenuConverDto(m)
			node.Children = build(m.ID)
			out = append(out, node)
		}
		return out
	}
	return build(0)
}
