package file

import (
	"net/http"

	logicfile "github.com/mzjianlu/go-backstage-template/internal/logic/file"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	reqfile "github.com/mzjianlu/go-backstage-template/internal/types/req/file"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// MergeChunkHandler 合并切片并落盘。
func MergeChunkHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var req reqfile.ChunkMergeRequest
		if err := httpx.ParsePost(c, &req); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		l := logicfile.NewMergeChunkLogic(c, svctx)
		out, err := l.MergeChunk(&req)
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess(out))
	}
}
