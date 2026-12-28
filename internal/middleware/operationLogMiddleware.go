package middleware

import (
	"bytes"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/common/types"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/utils"
	"github.com/mzjianlu/gokit/serializable/json"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

type operationLogWriter struct {
	gin.ResponseWriter
	body bytes.Buffer
}

func (w *operationLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *operationLogWriter) WriteString(s string) (int, error) {
	w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}

// OperationLogMiddleware 在路由匹配且资源开启日志时记录操作结果。
func OperationLogMiddleware(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		module, resource := matchPermissionResource(c, svctx, path, c.Request.Method)
		if resource == nil || !resource.Log {
			c.Next()
			return
		}

		writer := &operationLogWriter{ResponseWriter: c.Writer}
		c.Writer = writer
		c.Next()
		c.Writer = writer.ResponseWriter
		writeOperationLog(c, svctx, module, writer)
	}
}

func matchPermissionResource(c httpx.Context, svctx *svc.ServiceContext, path, method string) (string, *types.PermissionResource) {
	perms, err := svctx.Dao.Permission.FindAll(c.Request.Context())
	if err != nil {
		logz.Error("查询权限失败", logz.Err(err))
		return "", nil
	}
	for _, perm := range perms {
		if perm == nil {
			continue
		}
		for i := range perm.Resources {
			item := perm.Resources[i]
			if item.Action != method {
				continue
			}
			if resourcePathMatch(path, item.Resource) {
				return perm.Name, &item
			}
		}
	}
	return "", nil
}

func resourcePathMatch(path, resource string) bool {
	if path == resource {
		return true
	}
	return trimPathSlash(path) == trimPathSlash(resource)
}

func trimPathSlash(path string) string {
	if path == "/" {
		return path
	}
	return strings.TrimSuffix(path, "/")
}

func writeOperationLog(c httpx.Context, svctx *svc.ServiceContext, module string, writer *operationLogWriter) {
	userID := utils.UserIDInt64(c)
	ip := c.ClientIP()
	if userID == 0 || module == "" || ip == "" {
		logz.Error("写入操作日志失败", logz.String("reason", "操作人或操作IP为空"))
		return
	}

	u, err := svctx.Dao.User.FindEntityByID(c.Request.Context(), userID)
	if err != nil {
		logz.Error("查询操作人失败", logz.Err(err))
		return
	}
	if u == nil || u.Nickname == "" {
		logz.Error("写入操作日志失败", logz.String("reason", "操作人为空"))
		return
	}

	status := enum.Status3Failed
	var resp httpx.Response[any]
	if err = json.Unmarshal(writer.body.Bytes(), &resp); err != nil {
		logz.Error("解析操作响应失败", logz.Err(err))
	} else if resp.Code == httpx.CodeSuccess {
		status = enum.Status3Success
	}

	_, err = svctx.Dao.OperationLog.Create(c.Request.Context(), nil, &model.OperationLog{
		OperatorID: u.ID,
		Nickname:   u.Nickname,
		Module:     module,
		IP:         ip,
		Location:   loginLocation(svctx, ip),
		Status:     status,
	})
	if err != nil {
		logz.Error("写入操作日志失败", logz.Err(err))
	}
}
