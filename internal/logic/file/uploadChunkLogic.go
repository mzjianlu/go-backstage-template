package file

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"

	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/utils"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// UploadChunkLogic 上传单个分片。
type UploadChunkLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewUploadChunkLogic 创建上传分片逻辑。
func NewUploadChunkLogic(c httpx.Context, svctx *svc.ServiceContext) *UploadChunkLogic {
	return &UploadChunkLogic{c: c, svctx: svctx}
}

// UploadChunk 将分片写入临时目录。
func (l *UploadChunkLogic) UploadChunk(hash string, index int, fh *multipart.FileHeader) error {
	if utils.UserIDInt64(l.c) == 0 {
		return fmt.Errorf("未登录")
	}
	if fh == nil || fh.Size <= 0 {
		return fmt.Errorf("分片内容为空")
	}

	dst, err := utils.ChunkPath(hash, index)
	if err != nil {
		logz.Error("定位分片路径失败", logz.Err(err))
		return fmt.Errorf("上传分片失败")
	}

	src, err := fh.Open()
	if err != nil {
		logz.Error("打开分片失败", logz.Err(err))
		return fmt.Errorf("上传分片失败")
	}
	defer src.Close()

	out, err := os.Create(dst)
	if err != nil {
		logz.Error("创建分片文件失败", logz.Err(err))
		return fmt.Errorf("上传分片失败")
	}
	defer out.Close()

	if _, err = io.Copy(out, src); err != nil {
		logz.Error("写入分片失败", logz.Err(err))
		_ = os.Remove(dst)
		return fmt.Errorf("上传分片失败")
	}
	return nil
}
