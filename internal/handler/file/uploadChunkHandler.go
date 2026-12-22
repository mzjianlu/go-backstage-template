package file

import (
	"net/http"
	"strconv"

	"github.com/mzjianlu/go-backstage-template/internal/common/constant"
	logicfile "github.com/mzjianlu/go-backstage-template/internal/logic/file"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	reqfile "github.com/mzjianlu/go-backstage-template/internal/types/req/file"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

func parseFormInt(raw string) (int, bool) {
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, false
	}
	return n, raw != "" && strconv.Itoa(n) == raw
}

// UploadChunkHandler 上传单个分片。
func UploadChunkHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		index, indexOK := parseFormInt(c.PostForm("index"))
		total, totalOK := parseFormInt(c.PostForm("total"))
		req := reqfile.ChunkUploadRequest{Hash: c.PostForm("hash")}
		if indexOK {
			req.Index = index
		} else {
			req.Index = -1
		}
		if totalOK {
			req.Total = total
		}
		if err := req.Validate(); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		fh, err := c.FormFile(constant.FileField)
		if err != nil || fh == nil {
			c.JSON(http.StatusOK, httpx.Error[any]("请选择分片文件", nil))
			return
		}

		l := logicfile.NewUploadChunkLogic(c, svctx)
		if err = l.UploadChunk(req.Hash, req.Index, fh); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess[any](nil))
	}
}
