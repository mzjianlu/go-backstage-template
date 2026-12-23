package user

import (
	"fmt"

	"github.com/mzjianlu/go-backstage-template/internal/common/types"
	userDto "github.com/mzjianlu/go-backstage-template/internal/dto/user"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/user"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// GetUserPageLogic 获取用户分页业务。
type GetUserPageLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewGetUserPageLogic 创建获取用户分页逻辑。
func NewGetUserPageLogic(c httpx.Context, svctx *svc.ServiceContext) *GetUserPageLogic {
	return &GetUserPageLogic{c: c, svctx: svctx}
}

// GetUserPage 分页获取用户。
func (l *GetUserPageLogic) GetUserPage(pageReq *user.UserPageRequest) (*httpx.Page[userDto.UserDto], error) {
	items, total, err := l.svctx.Dao.User.Page(l.c.Request.Context(), pageReq)
	if err != nil {
		logz.Error("查询用户分页失败", logz.Err(err))
		return nil, fmt.Errorf("获取用户分页失败")
	}

	records := make([]*userDto.UserDto, 0, len(items))
	for i := range items {
		items[i].Extra = types.UserExtra{}
		records = append(records, &items[i])
	}

	return &httpx.Page[userDto.UserDto]{
		Current: pageReq.Current,
		Size:    pageReq.Size,
		Total:   total,
		Records: records,
		HasMore: pageReq.Current*pageReq.Size < total,
	}, nil
}
