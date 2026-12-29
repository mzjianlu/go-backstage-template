package middleware

import (
	"bytes"
	"io"
	"net"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/gokit/serializable/json"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

type loginLogWriter struct {
	gin.ResponseWriter
	body bytes.Buffer
}

func (w *loginLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *loginLogWriter) WriteString(s string) (int, error) {
	w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}

// LoginLogMiddleware 在登录响应写出后记录成功或失败及对应数据。
func LoginLogMiddleware(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var body []byte
		if c.Request.Body != nil {
			var err error
			body, err = io.ReadAll(c.Request.Body)
			if err != nil {
				logz.Error("读取登录请求失败", logz.Err(err))
			}
			_ = c.Request.Body.Close()
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(body))

		writer := &loginLogWriter{ResponseWriter: c.Writer}
		c.Writer = writer
		c.Next()
		c.Writer = writer.ResponseWriter
		writeLoginLog(c, svctx, body, writer.body.Bytes())
	}
}

func writeLoginLog(c httpx.Context, svctx *svc.ServiceContext, reqBody, respBody []byte) {
	u := loginUser(c, svctx, reqBody)
	ip := c.ClientIP()
	if u == nil || u.Nickname == "" || ip == "" {
		logz.Error("写入登录日志失败", logz.String("reason", "登录人或登录IP为空"))
		return
	}

	status := enum.Status2Failed
	message := ""
	var resp httpx.Response[any]
	if err := json.Unmarshal(respBody, &resp); err != nil {
		logz.Error("解析登录响应失败", logz.Err(err))
	} else {
		message = resp.Message
		if resp.Code == httpx.CodeSuccess {
			status = enum.Status2Success
		}
	}

	_, err := svctx.Dao.LoginLog.Create(c.Request.Context(), nil, &model.LoginLog{
		UserID:   u.ID,
		Account:  u.Nickname,
		IP:       ip,
		Location: loginLocation(svctx, ip),
		Os:       loginOS(c.GetHeader("User-Agent")),
		Status:   status,
		Message:  message,
	})
	if err != nil {
		logz.Error("写入登录日志失败", logz.Err(err))
	}
}

func loginUser(c httpx.Context, svctx *svc.ServiceContext, body []byte) *model.User {
	var req struct {
		Phone string `json:"phone"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		return nil
	}
	if req.Phone == "" {
		return nil
	}
	u, err := svctx.Dao.User.FindByPhone(c.Request.Context(), req.Phone)
	if err != nil {
		logz.Error("查询登录人失败", logz.Err(err))
		return nil
	}
	return u
}

func loginLocation(svctx *svc.ServiceContext, ip string) string {
	parsed := net.ParseIP(ip)
	if parsed != nil && parsed.IsLoopback() {
		return "本地"
	}
	if parsed != nil {
		if ip4 := parsed.To4(); ip4 != nil && ip4[0] == 192 && ip4[1] == 168 {
			return "局域网"
		}
	}
	return loginRegion(svctx.IP2Region.Search(ip))
}

func loginRegion(region string) string {
	_, rest, ok := strings.Cut(region, "|")
	if !ok {
		return region
	}
	province, rest, ok := strings.Cut(rest, "|")
	if !ok {
		return province
	}
	city, _, _ := strings.Cut(rest, "|")
	if city == "" {
		return province
	}
	if province == "" {
		return city
	}
	return province + "|" + city
}

func loginOS(ua string) string {
	switch {
	case strings.Contains(ua, "Android"):
		return "Android"
	case strings.Contains(ua, "iPhone"), strings.Contains(ua, "iPad"):
		return "iOS"
	case strings.Contains(ua, "Windows"):
		return "Windows"
	case strings.Contains(ua, "Mac OS"), strings.Contains(ua, "Macintosh"):
		return "macOS"
	case strings.Contains(ua, "Linux"):
		return "Linux"
	default:
		return ""
	}
}
