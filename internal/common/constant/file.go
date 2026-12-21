package constant

const (
	// FileField 上传表单的文件字段名。
	FileField = "file"
	// MaxOrigNameLen 原始文件名最大长度，按字符计。
	MaxOrigNameLen = 255

	// ResourcesDir 资源目录名。用 gokit/path/file 的 RunJoin 拼到运行目录下。
	ResourcesDir = "resources"
	// FileDir resources 下已合并文件的目录名。
	FileDir = "file"
	// ChunkTempDir resources 下切片临时目录名。
	ChunkTempDir = "temp/chunk"
	// MaxChunkCount 单次切片上传最大分片数。
	MaxChunkCount = 100
)
