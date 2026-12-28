package loginLog

import (
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
)

// LoginLogDto 登录日志对外传输对象。
type LoginLogDto struct {
	ID        string       `json:"id"`
	UserID    string       `json:"user_id"`
	Account   string       `json:"account"`
	IP        string       `json:"ip"`
	Location  string       `json:"location"`
	OS        string       `json:"os"`
	Status    enum.Status2 `json:"status"`
	Message   string       `json:"message"`
	CreatedAt string       `json:"created_at"`
}
