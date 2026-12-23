package file

import (
	"fmt"

	fileDto "github.com/mzjianlu/go-backstage-template/internal/dto/file"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	reqfile "github.com/mzjianlu/go-backstage-template/internal/types/req/file"
	"github.com/mzjianlu/go-backstage-template/internal/utils"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// InitChunkLogic 初始化切片上传。
type InitChunkLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewInitChunkLogic 创建初始化切片上传逻辑。
func NewInitChunkLogic(c httpx.Context, svctx *svc.ServiceContext) *InitChunkLogic {
	return &InitChunkLogic{c: c, svctx: svctx}
}

// InitChunk 创建临时目录并返回已上传分片索引。
func (l *InitChunkLogic) InitChunk(r *reqfile.ChunkInitRequest) (*fileDto.ChunkInitDto, error) {
	if utils.UserIDInt64(l.c) == 0 {
		return nil, fmt.Errorf("未登录")
	}
	if _, err := utils.ChunkDir(r.Hash); err != nil {
		logz.Error("创建切片目录失败", logz.Err(err))
		return nil, fmt.Errorf("初始化切片上传失败")
	}
	uploaded, err := utils.ListUploaded(r.Hash)
	if err != nil {
		logz.Error("读取已上传分片失败", logz.Err(err))
		return nil, fmt.Errorf("初始化切片上传失败")
	}
	return &fileDto.ChunkInitDto{Hash: r.Hash, Uploaded: uploaded}, nil
}
