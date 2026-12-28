package user

import (
	"fmt"
	"strconv"

	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/user"
	database "github.com/mzjianlu/go-databasts/ent_database"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// BulkDeleteUserLogic 批量删除用户业务。
type BulkDeleteUserLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewBulkDeleteUserLogic 创建批量删除用户逻辑。
func NewBulkDeleteUserLogic(c httpx.Context, svctx *svc.ServiceContext) *BulkDeleteUserLogic {
	return &BulkDeleteUserLogic{c: c, svctx: svctx}
}

// BulkDeleteUser 按主键列表批量删除用户。
func (l *BulkDeleteUserLogic) BulkDeleteUser(r *user.UserBulkDeleteRequest) error {
	ctx := l.c.Request.Context()
	ids := make([]int64, 0, len(r.IDs))
	seen := make(map[int64]struct{}, len(r.IDs))
	for _, raw := range r.IDs {
		id, _ := strconv.ParseInt(raw, 10, 64)
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}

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
		ids = append(ids, id)
	}

	err := database.Transaction(ctx, l.svctx.DB.Client, func(tx *model.Tx) error {
		if err := l.svctx.Dao.UserRole.DeleteByUserIDs(ctx, tx, ids); err != nil {
			return err
		}
		return l.svctx.Dao.User.BulkDelete(ctx, tx, ids)
	})
	if err != nil {
		if model.IsNotFound(err) {
			return fmt.Errorf("用户不存在")
		}
		logz.Error("删除用户失败", logz.Err(err))
		return fmt.Errorf("删除用户失败")
	}
	for _, id := range ids {
		if _, err := l.svctx.Dao.User.DelCacheByID(ctx, id); err != nil {
			logz.Error("清理用户缓存失败", logz.Err(err))
			return fmt.Errorf("删除用户失败")
		}
		if err := l.svctx.Cache.DeleteUserToken(ctx, id); err != nil {
			logz.Error("清理用户令牌失败", logz.Err(err))
			return fmt.Errorf("删除用户失败")
		}
	}
	return nil
}
