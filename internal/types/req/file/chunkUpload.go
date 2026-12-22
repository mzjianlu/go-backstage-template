package file

import (
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/go-backstage-template/internal/common/constant"
	"github.com/mzjianlu/gokit/validate/ozzorules"
)

// ChunkUploadRequest 上传单个分片。
type ChunkUploadRequest struct {
	Hash  string
	Index int
	Total int
}

// Validate 校验分片上传参数。
func (r ChunkUploadRequest) Validate() error {
	if err := validation.Validate(r.Hash, validation.Required.Error("文件哈希不能为空"), validation.Match(ozzorules.ChunkHashPattern).Error("文件哈希不合法")); err != nil {
		return err
	}
	if r.Index < 0 {
		return fmt.Errorf("分片序号不合法")
	}
	if err := validation.Validate(r.Total, validation.Required.Error("分片总数不合法"), validation.Min(1).Error("分片总数不合法"), validation.Max(constant.MaxChunkCount).Error("分片总数不合法")); err != nil {
		return err
	}
	if r.Index >= r.Total {
		return fmt.Errorf("分片序号不合法")
	}
	return nil
}
