package file

import (
	"fmt"

	"github.com/mzjianlu/gokit/path/file"
	"github.com/mzjianlu/gokit/validate/rules"
	"github.com/mzjianlu/go-backstage-template/internal/common/constant"
)

// ChunkInitRequest 初始化切片上传。
type ChunkInitRequest file.Chunk

// Validate 校验初始化切片上传请求。
func (r ChunkInitRequest) Validate() error {
	if err := rules.Chunk(file.Chunk(r)); err != nil {
		return err
	}
	if r.Total > constant.MaxChunkCount {
		return fmt.Errorf("分片数量不合法")
	}
	return nil
}
