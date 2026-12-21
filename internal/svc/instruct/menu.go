package instruct

import (
	"fmt"

	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-backstage-template/etc"
	"github.com/mzjianlu/gokit/serializable/json"
	"github.com/mzjianlu/tangyuan/core/logz"
)

const menusName = "menus.json"

// menuDef 菜单种子定义，对应嵌入的 etc/casbin/menus.json。
type menuDef struct {
	Name       string        `json:"name"`
	Type       enum.MenuType `json:"type"`
	Path       string        `json:"path"`
	Permission string        `json:"permission"`
	Sort       int           `json:"sort"`
	Children   []menuDef     `json:"children"`
}

// loadMenuDefs 使用 go-kit/serializable/json 解析菜单种子 JSON。
func loadMenuDefs() ([]menuDef, error) {
	var defs []menuDef
	if err := json.Unmarshal(etc.Menus, &defs); err != nil {
		logz.Error("解析菜单种子失败", logz.Err(err))
		return nil, fmt.Errorf("解析菜单种子失败")
	}
	if len(defs) == 0 {
		return nil, fmt.Errorf("菜单种子 %s 为空", menusName)
	}
	if err := validateMenuDefs(defs, menusName); err != nil {
		return nil, err
	}
	return defs, nil
}

func validateMenuDefs(defs []menuDef, file string) error {
	for i, d := range defs {
		if d.Name == "" || d.Path == "" || !d.Type.Valid() {
			return fmt.Errorf("菜单种子文件 %s 第 %d 项字段不完整", file, i+1)
		}
		if d.Type == enum.MenuTypeButton && d.Permission == "" {
			return fmt.Errorf("菜单种子文件 %s 路径 %s: 按钮必须绑定权限编码", file, d.Path)
		}
		if err := validateMenuDefs(d.Children, file); err != nil {
			return err
		}
	}
	return nil
}

func validateMenuPermissions(defs []menuDef, codes map[string]struct{}) error {
	for _, d := range defs {
		if d.Permission != "" {
			if _, ok := codes[d.Permission]; !ok {
				return fmt.Errorf("菜单种子 %s 路径 %s: 权限编码 %s 不存在", menusName, d.Path, d.Permission)
			}
		}
		if err := validateMenuPermissions(d.Children, codes); err != nil {
			return err
		}
	}
	return nil
}

func permissionCodeSet(defs []permissionDef) map[string]struct{} {
	out := make(map[string]struct{}, len(defs))
	for _, d := range defs {
		out[d.Code] = struct{}{}
	}
	return out
}
