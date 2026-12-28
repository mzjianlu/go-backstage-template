package instruct

import (
	"fmt"
	"reflect"

	"github.com/mzjianlu/go-backstage-template/etc"
	"github.com/mzjianlu/go-backstage-template/internal/common/types"
	"github.com/mzjianlu/gokit/serializable/json"
	"github.com/mzjianlu/tangyuan/core/logz"
)

const permissionsName = "permissions.json"

// permissionDef 权限种子定义，对应嵌入的 etc/casbin/permissions.json。
type permissionDef struct {
	Code      string                     `json:"code"`
	Name      string                     `json:"name"`
	Resources []types.PermissionResource `json:"resources"`
}

// loadPermissionDefs 使用 go-kit/serializable/json 解析权限种子 JSON。
func loadPermissionDefs() ([]permissionDef, error) {
	var defs []permissionDef
	if err := json.Unmarshal(etc.Permissions, &defs); err != nil {
		logz.Error("解析权限种子失败", logz.Err(err))
		return nil, fmt.Errorf("解析权限种子失败")
	}
	if len(defs) == 0 {
		return nil, fmt.Errorf("权限种子 %s 为空", permissionsName)
	}
	for i, d := range defs {
		if d.Code == "" || d.Name == "" || len(d.Resources) == 0 {
			return nil, fmt.Errorf("权限种子 %s 第 %d 项字段不完整", permissionsName, i+1)
		}
		for j, r := range d.Resources {
			if r.Name == "" || r.Resource == "" || r.Action == "" {
				return nil, fmt.Errorf("权限种子 %s 第 %d 项 resources 第 %d 项字段不完整", permissionsName, i+1, j+1)
			}
		}
	}
	return defs, nil
}

func resourcesEqual(a, b []types.PermissionResource) bool {
	return reflect.DeepEqual(a, b)
}
