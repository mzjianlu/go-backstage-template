package types

// PermissionResource 权限绑定的一条接口。
type PermissionResource struct {
	Name     string `json:"name"`
	Resource string `json:"resource"`
	Action   string `json:"action"`
	Log      bool   `json:"log"`
}
