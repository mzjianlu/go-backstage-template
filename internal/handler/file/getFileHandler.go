package file

import (
	"net/http"
	"regexp"

	"github.com/mzjianlu/go-backstage-template/internal/common/constant"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	kitfile "github.com/mzjianlu/gokit/path/file"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// fileName 只允许汤圆本地上传生成的文件名。
var fileName = regexp.MustCompile(`^[0-9a-f]{32}\.[A-Za-z0-9]{1,16}$`)

// GetFileHandler 按文件名读取已上传文件。
func GetFileHandler(_ *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		name := c.Param("name")
		if !fileName.MatchString(name) {
			c.String(http.StatusNotFound, httpx.NotFoundMessage)
			c.Abort()
			return
		}

		dst, err := kitfile.RunJoin(constant.ResourcesDir, constant.FileDir, name)
		if err != nil {
			c.String(http.StatusNotFound, httpx.NotFoundMessage)
			c.Abort()
			return
		}
		c.File(dst)
	}
}
