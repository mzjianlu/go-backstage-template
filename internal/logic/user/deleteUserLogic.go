package user

import (
	"fmt"

	"github.com/mzjianlu/go-backstage-template/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/user"
	database "github.com/mzjianlu/go-databasts/ent_database"
	"github.com/mzjianlu/gokit/convert/typeconv"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// DeleteUserLogic 删除单个用户业务。
type DeleteUserLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewDeleteUserLogic 创建删除单个用户逻辑。
func NewDeleteUserLogic(c httpx.Context, svctx *svc.ServiceContext) *DeleteUserLogic {
	return &DeleteUserLogic{c: c, svctx: svctx}
}

// DeleteUser 按主键删除单个用户。
func (l *DeleteUserLogic) DeleteUser(r *user.UserDeleteRequest) error {
	ctx := l.c.Request.Context()
	id := typeconv.ParseInt64(r.ID)

	exist, err := l.svctx.Dao.User.FindByID(ctx, id)
	if err != nil {
		logz.Error("查询用户失败", logz.Err(err))
		return fmt.Errorf("删除用户失败")
	}
	if exist == nil {
		return fmt.Errorf("用户不存在")
	}
	if exist.Founder == enum.FounderYes {
		return fmt.Errorf("不能删除创始人")
	}

	err = database.Transaction(ctx, l.svctx.DB.Client, func(tx *model.Tx) error {
		return l.svctx.Dao.User.Delete(ctx, tx, id)
	})
	if err != nil {
		if model.IsNotFound(err) {
			return fmt.Errorf("用户不存在")
		}
		logz.Error("删除用户失败", logz.Err(err))
		return fmt.Errorf("删除用户失败")
	}
	if _, err := l.svctx.Dao.User.DelCacheByID(ctx, id); err != nil {
		logz.Error("清理用户缓存失败", logz.Err(err))
		return fmt.Errorf("删除用户失败")
	}
	if err := l.svctx.Cache.DeleteUserToken(ctx, id); err != nil {
		logz.Error("清理用户令牌失败", logz.Err(err))
		return fmt.Errorf("删除用户失败")
	}
	return nil
}
