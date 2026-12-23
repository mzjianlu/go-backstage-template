package file

// FileDto 已落盘文件信息。
type FileDto struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	OrigName string `json:"orig_name"`
	Path     string `json:"path"`
	Size     int64  `json:"size"`
	Ext      string `json:"ext"`
}

// ChunkInitDto 切片上传初始化结果。
type ChunkInitDto struct {
	Hash     string `json:"hash"`
	Uploaded []int  `json:"uploaded"`
}

// ChunkStatusDto 切片上传进度。
type ChunkStatusDto struct {
	Hash     string `json:"hash"`
	Uploaded []int  `json:"uploaded"`
}
