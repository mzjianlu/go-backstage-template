package enum

// UploadType 上传类型（最小整型）。
type UploadType int8

const (
	// UploadTypeLocal 本地上传。
	UploadTypeLocal UploadType = 1
)

// Valid 是否为已定义的上传类型。
func (t UploadType) Valid() bool {
	return t == UploadTypeLocal
}
