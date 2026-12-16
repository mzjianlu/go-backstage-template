package file

import (
	"net/http"
	"regexp"

	"github.com/mzjianlu/go-backstage-template/common/constant"
	"github.com/mzjianlu/go-backstage-template/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/gokit/convert/typeconv"
	kitfile "github.com/mzjianlu/gokit/path/file"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// fileName 只允许汤圆本地上传生成的文件名。
var fileName = regexp.MustCompile(`^[0-9a-f]{32}\.[A-Za-z0-9]{1,16}$`)

// GetFileHandler 按 mode 读取文件；本地目录使用 mode.Dir()。
func GetFileHandler(_ *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		mode := enum.StorageMode(typeconv.ParseInt8(c.Param("mode")))
		if !mode.Valid() {
			c.String(http.StatusNotFound, httpx.NotFoundMessage)
			c.Abort()
			return
		}

		name := c.Param("name")
		if !fileName.MatchString(name) {
			c.String(http.StatusNotFound, httpx.NotFoundMessage)
			c.Abort()
			return
		}

		dst, err := kitfile.RunJoin(constant.ResourcesDir, mode.Dir(), name)
		if err != nil {
			c.String(http.StatusNotFound, httpx.NotFoundMessage)
			c.Abort()
			return
		}
		c.File(dst)
	}
}
