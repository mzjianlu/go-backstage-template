package file

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/gokit/validate/ozzorules"
)

// ChunkStatusRequest 查询切片上传进度。
type ChunkStatusRequest struct {
	Hash string
}

// Validate 校验分片进度查询参数。
func (r ChunkStatusRequest) Validate() error {
	return validation.Validate(r.Hash, validation.Required.Error("文件哈希不能为空"), validation.Match(ozzorules.ChunkHashPattern).Error("文件哈希不合法"))
}
