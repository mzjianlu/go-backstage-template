package menu

import "github.com/mzjianlu/go-backstage-template/internal/common/enum"

// MenuDto 菜单对外传输对象。
type MenuDto struct {
	ID       string        `json:"id"`
	ParentID string        `json:"parent_id"`
	Name     string        `json:"name"`
	Type     enum.MenuType `json:"type"`
	Path     string        `json:"path"`
	Sort     int           `json:"sort"`
	Children []MenuDto     `json:"children,omitempty"`
}
