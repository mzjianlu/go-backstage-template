package enum

// StorageMode 本地文件存储模式（最小整型），对应 resources 下子目录。
type StorageMode int8

const (
	// StorageModeFile 通用文件（含切片合并结果）。
	StorageModeFile StorageMode = 1
	// StorageModeAvatar 头像。
	StorageModeAvatar StorageMode = 2
)

// Valid 是否为已定义的存储模式。
func (m StorageMode) Valid() bool {
	switch m {
	case StorageModeFile, StorageModeAvatar:
		return true
	default:
		return false
	}
}

// Dir 返回 resources 下的子目录名（仅用于本地落盘）。
func (m StorageMode) Dir() string {
	switch m {
	case StorageModeFile:
		return "file"
	case StorageModeAvatar:
		return "avatar"
	default:
		return ""
	}
}
