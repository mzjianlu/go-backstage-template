package enum

// MenuType 菜单类型（最小整型）。
type MenuType int8

const (
	// MenuTypeDirectory 目录。
	MenuTypeDirectory MenuType = 1
	// MenuTypeMenu 菜单。
	MenuTypeMenu MenuType = 2
	// MenuTypeButton 按钮。
	MenuTypeButton MenuType = 3
	// MenuTypeLink 外链。
	MenuTypeLink MenuType = 4
)

// Valid 是否为已定义的菜单类型。
func (t MenuType) Valid() bool {
	switch t {
	case MenuTypeDirectory, MenuTypeMenu, MenuTypeButton, MenuTypeLink:
		return true
	default:
		return false
	}
}
