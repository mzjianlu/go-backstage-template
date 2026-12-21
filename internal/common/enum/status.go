package enum

// Status 状态（最小整型）。
type Status int8

const (
	// StatusDisabled 禁用。
	StatusDisabled Status = 0
	// StatusEnabled 启用。
	StatusEnabled Status = 1
)
