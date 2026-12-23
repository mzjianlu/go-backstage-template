package file

import (
	"fmt"

	fileDto "github.com/mzjianlu/go-backstage-template/internal/dto/file"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/utils"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// GetChunkStatusLogic 查询切片上传进度。
type GetChunkStatusLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewGetChunkStatusLogic 创建查询切片进度逻辑。
func NewGetChunkStatusLogic(c httpx.Context, svctx *svc.ServiceContext) *GetChunkStatusLogic {
	return &GetChunkStatusLogic{c: c, svctx: svctx}
}

// GetChunkStatus 返回已上传分片索引。
func (l *GetChunkStatusLogic) GetChunkStatus(hash string) (*fileDto.ChunkStatusDto, error) {
	if utils.UserIDInt64(l.c) == 0 {
		return nil, fmt.Errorf("未登录")
	}
	uploaded, err := utils.ListUploaded(hash)
	if err != nil {
		logz.Error("读取已上传分片失败", logz.Err(err))
		return nil, fmt.Errorf("查询分片进度失败")
	}
	return &fileDto.ChunkStatusDto{Hash: hash, Uploaded: uploaded}, nil
}
