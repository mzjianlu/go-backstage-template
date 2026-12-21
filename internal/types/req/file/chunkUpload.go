package file

import (
	"fmt"

	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
	"github.com/mzjianlu/go-backstage-template/internal/common/constant"
)

// ChunkUploadRequest 上传单个分片。
type ChunkUploadRequest struct {
	Hash  string
	Index int
	Total int
}

// Validate 校验分片上传参数。
func (r ChunkUploadRequest) Validate() error {
	if err := validate.Validate(r.Hash, rules.Required("文件哈希不能为空"), rules.Match(rules.ChunkHashPattern, "文件哈希不合法")); err != nil {
		return err
	}
	if r.Index < 0 {
		return fmt.Errorf("分片序号不合法")
	}
	if err := validate.Validate(r.Total, rules.Required("分片总数不合法"), rules.Min(1, "分片总数不合法"), rules.Max(constant.MaxChunkCount, "分片总数不合法")); err != nil {
		return err
	}
	if r.Index >= r.Total {
		return fmt.Errorf("分片序号不合法")
	}
	return nil
}
