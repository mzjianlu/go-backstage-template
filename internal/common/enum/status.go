package enum

// Status 状态（最小整型）。
type Status int8

const (
	// StatusDisabled 禁用。
	StatusDisabled Status = 0
	// StatusEnabled 启用。
	StatusEnabled Status = 1
)

// Status2 登录状态（最小整型）。
type Status2 int8

const (
	// Status2Failed 失败。
	Status2Failed Status2 = 0
	// Status2Success 成功。
	Status2Success Status2 = 1
)

// Valid 是否为已定义的登录状态。
func (s Status2) Valid() bool {
	return s == Status2Failed || s == Status2Success
}

// Status3 操作状态（最小整型）。
type Status3 int8

const (
	// Status3Failed 失败。
	Status3Failed Status3 = 0
	// Status3Success 成功。
	Status3Success Status3 = 1
)

// Valid 是否为已定义的操作状态。
func (s Status3) Valid() bool {
	return s == Status3Failed || s == Status3Success
}
