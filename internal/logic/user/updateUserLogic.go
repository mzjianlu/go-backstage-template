package user

import (
	"fmt"
	"strconv"

	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	userDto "github.com/mzjianlu/go-backstage-template/internal/dto/user"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/user"
	"github.com/mzjianlu/go-backstage-template/internal/utils"
	database "github.com/mzjianlu/go-databasts/ent_database"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// UpdateUserLogic 更新用户业务。
type UpdateUserLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewUpdateUserLogic 创建更新用户逻辑。
func NewUpdateUserLogic(c httpx.Context, svctx *svc.ServiceContext) *UpdateUserLogic {
	return &UpdateUserLogic{c: c, svctx: svctx}
}

// UpdateUser 同步更新用户昵称、手机号和角色。
func (l *UpdateUserLogic) UpdateUser(r *user.UserUpdateRequest) (*userDto.UserDto, error) {
	id, _ := strconv.ParseInt(r.ID, 10, 64)
	ctx := l.c.Request.Context()

	user, err := l.svctx.Dao.User.FindByID(ctx, id)
	if err != nil {
		logz.Error("查询用户失败", logz.Err(err))
		return nil, fmt.Errorf("更新用户失败")
	}
	if user == nil {
		return nil, fmt.Errorf("用户不存在")
	}
	if user.Founder == enum.FounderYes && id != utils.UserIDInt64(l.c) {
		return nil, fmt.Errorf("不能编辑创始人")
	}
	if user.Phone != r.Phone {
		return nil, fmt.Errorf("手机号已存在")
	}

	roleIDs := l.uniqueRoleIDs(r.Roles)
	if len(roleIDs) > 0 {
		n, err := l.svctx.Dao.Role.CountByIDs(ctx, roleIDs)
		if err != nil {
			logz.Error("查询角色失败", logz.Err(err))
			return nil, fmt.Errorf("更新用户失败")
		}
		if n != len(roleIDs) {
			return nil, fmt.Errorf("角色不存在")
		}
	}

	err = database.Transaction(ctx, l.svctx.DB.Client, func(tx *model.Tx) error {
		if err := l.svctx.Dao.User.Update(ctx, tx, &model.User{
			ID:       id,
			Nickname: r.Nickname,
			Phone:    r.Phone,
			Extra:    user.Extra,
		}); err != nil {
			return err
		}
		if err := l.svctx.Dao.UserRole.DeleteByUserID(ctx, tx, id); err != nil {
			return err
		}
		return l.svctx.Dao.UserRole.Create(ctx, tx, id, roleIDs)
	})
	if err != nil {
		if model.IsNotFound(err) {
			return nil, fmt.Errorf("用户不存在")
		}
		if model.IsConstraintError(err) {
			return nil, fmt.Errorf("手机号已存在")
		}
		logz.Error("更新用户失败", logz.Err(err))
		return nil, fmt.Errorf("更新用户失败")
	}
	if _, err = l.svctx.Dao.User.DelCacheByID(ctx, id); err != nil {
		logz.Error("清理用户缓存失败", logz.Err(err))
		return nil, fmt.Errorf("更新用户失败")
	}
	if !sameRoleIDs(user.RoleIDs, roleIDs) {
		if err = l.svctx.Cache.DeleteUserToken(ctx, id); err != nil {
			logz.Error("清理用户令牌失败", logz.Err(err))
			return nil, fmt.Errorf("更新用户失败")
		}
	}
	updated, err := l.svctx.Dao.User.FindByID(ctx, id)
	if err != nil {
		logz.Error("查询更新后的用户失败", logz.Err(err))
		return nil, fmt.Errorf("更新用户失败")
	}
	if updated == nil {
		return nil, fmt.Errorf("用户不存在")
	}
	return updated, nil
}

func (l *UpdateUserLogic) uniqueRoleIDs(ids []string) []int64 {
	out := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, s := range ids {
		id, _ := strconv.ParseInt(s, 10, 64)
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func sameRoleIDs(current []string, next []int64) bool {
	if len(current) != len(next) {
		return false
	}
	seen := make(map[int64]struct{}, len(current))
	for _, raw := range current {
		id, _ := strconv.ParseInt(raw, 10, 64)
		seen[id] = struct{}{}
	}
	if len(seen) != len(next) {
		return false
	}
	for _, id := range next {
		if _, ok := seen[id]; !ok {
			return false
		}
	}
	return true
}
