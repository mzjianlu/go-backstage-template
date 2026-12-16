package file

import (
	"net/http"

	"github.com/mzjianlu/tangyuan/core/httpx"
	logicfile "github.com/mzjianlu/go-backstage-template/internal/logic/file"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	reqfile "github.com/mzjianlu/go-backstage-template/internal/types/req/file"
)

// GetChunkStatusHandler 查询切片上传进度。
func GetChunkStatusHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		req := reqfile.ChunkStatusRequest{Hash: c.Param("hash")}
		if err := req.Validate(); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		l := logicfile.NewGetChunkStatusLogic(c, svctx)
		out, err := l.GetChunkStatus(req.Hash)
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.Success("成功", out))
	}
}
