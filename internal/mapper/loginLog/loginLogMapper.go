package loginLog

import (
	"strconv"

	loginLogDto "github.com/mzjianlu/go-backstage-template/internal/dto/loginLog"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/gokit/convert/timeconv"
)

// LoginLogConverDto 将登录日志 model 转为 LoginLogDto；row 为 nil 时返回零值。
func LoginLogConverDto(row *model.LoginLog) loginLogDto.LoginLogDto {
	if row == nil {
		return loginLogDto.LoginLogDto{}
	}
	return loginLogDto.LoginLogDto{
		ID:        strconv.FormatInt(row.ID, 10),
		UserID:    strconv.FormatInt(row.UserID, 10),
		Account:   row.Account,
		IP:        row.IP,
		Location:  row.Location,
		OS:        row.Os,
		Status:    row.Status,
		Message:   row.Message,
		CreatedAt: timeconv.FormatDateTime(row.CreatedAt),
	}
}
