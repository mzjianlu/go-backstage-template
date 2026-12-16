package file

import (
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
)

// ChunkStatusRequest 查询切片上传进度。
type ChunkStatusRequest struct {
	Hash string
}

// Validate 校验分片进度查询参数。
func (r ChunkStatusRequest) Validate() error {
	return validate.Validate(r.Hash, rules.Required("文件哈希不能为空"), rules.Match(rules.ChunkHashPattern, "文件哈希不合法"))
}
