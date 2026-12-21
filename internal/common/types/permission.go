package types

// PermissionResource 权限绑定的一条接口。
type PermissionResource struct {
	Resource string `json:"resource"`
	Action   string `json:"action"`
}
