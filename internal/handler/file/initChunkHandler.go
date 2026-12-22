package file

import (
	"net/http"

	logicfile "github.com/mzjianlu/go-backstage-template/internal/logic/file"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	reqfile "github.com/mzjianlu/go-backstage-template/internal/types/req/file"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// InitChunkHandler 初始化切片上传。
func InitChunkHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var req reqfile.ChunkInitRequest
		if err := httpx.ParsePost(c, &req); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		l := logicfile.NewInitChunkLogic(c, svctx)
		out, err := l.InitChunk(&req)
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess(out))
	}
}
