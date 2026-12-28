package loginLog

import (
	"fmt"

	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	loginLogDto "github.com/mzjianlu/go-backstage-template/internal/dto/loginLog"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/loginLog"
	"github.com/mzjianlu/go-backstage-template/internal/utils"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// GetLoginLogPageLogic 获取登录日志分页业务。
type GetLoginLogPageLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewGetLoginLogPageLogic 创建获取登录日志分页逻辑。
func NewGetLoginLogPageLogic(c httpx.Context, svctx *svc.ServiceContext) *GetLoginLogPageLogic {
	return &GetLoginLogPageLogic{c: c, svctx: svctx}
}

// GetLoginLogPage 分页获取登录日志。创始人不限制登录人，其他人只看自己。
func (l *GetLoginLogPageLogic) GetLoginLogPage(pageReq *loginLog.LoginLogPageRequest) (*httpx.Page[loginLogDto.LoginLogDto], error) {
	userID := utils.UserIDInt64(l.c)
	if userID == 0 {
		return nil, fmt.Errorf("当前用户无效")
	}

	ctx := l.c.Request.Context()
	current, err := l.svctx.Dao.User.FindEntityByID(ctx, userID)
	if err != nil {
		logz.Error("查询当前用户失败", logz.Err(err))
		return nil, fmt.Errorf("获取登录日志分页失败")
	}
	if current == nil {
		return nil, fmt.Errorf("当前用户无效")
	}

	queryUserID := userID
	if current.Founder == enum.FounderYes {
		queryUserID = 0
	}

	items, total, err := l.svctx.Dao.LoginLog.Page(ctx, queryUserID, pageReq)
	if err != nil {
		logz.Error("查询登录日志分页失败", logz.Err(err))
		return nil, fmt.Errorf("获取登录日志分页失败")
	}

	records := make([]*loginLogDto.LoginLogDto, 0, len(items))
	for i := range items {
		records = append(records, &items[i])
	}

	return &httpx.Page[loginLogDto.LoginLogDto]{
		Current: pageReq.Current,
		Size:    pageReq.Size,
		Total:   total,
		Records: records,
		HasMore: pageReq.Current*pageReq.Size < total,
	}, nil
}
