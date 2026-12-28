package user

import (
	"fmt"
	"strconv"

	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/user"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// EnableUserLogic 启用用户业务。
type EnableUserLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewEnableUserLogic 创建启用用户逻辑。
func NewEnableUserLogic(c httpx.Context, svctx *svc.ServiceContext) *EnableUserLogic {
	return &EnableUserLogic{c: c, svctx: svctx}
}

// EnableUser 按 ID 启用用户。
func (l *EnableUserLogic) EnableUser(r *user.UserEnableRequest) error {
	id, _ := strconv.ParseInt(r.ID, 10, 64)
	ctx := l.c.Request.Context()

	user, err := l.svctx.Dao.User.FindByID(ctx, id)
	if err != nil {
		logz.Error("查询用户失败", logz.Err(err))
		return fmt.Errorf("启用用户失败")
	}
	if user == nil {
		return fmt.Errorf("用户不存在")
	}

	if err := l.svctx.Dao.User.SwitchStatus(ctx, nil, id, enum.StatusEnabled); err != nil {
		if model.IsNotFound(err) {
			return fmt.Errorf("用户不存在")
		}
		logz.Error("启用用户失败", logz.Err(err))
		return fmt.Errorf("启用用户失败")
	}
	if _, err = l.svctx.Dao.User.DelCacheByID(ctx, id); err != nil {
		logz.Error("清理用户缓存失败", logz.Err(err))
		return fmt.Errorf("启用用户失败")
	}
	return nil
}
