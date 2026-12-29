package user

import (
	"fmt"

	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	userDto "github.com/mzjianlu/go-backstage-template/internal/dto/user"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/user"
	"github.com/mzjianlu/go-backstage-template/internal/utils"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// UpdateProfileLogic 更新当前用户资料。
type UpdateProfileLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewUpdateProfileLogic 创建更新当前用户资料逻辑。
func NewUpdateProfileLogic(c httpx.Context, svctx *svc.ServiceContext) *UpdateProfileLogic {
	return &UpdateProfileLogic{c: c, svctx: svctx}
}

// UpdateProfile 更新当前登录用户的昵称、手机号和头像。
func (l *UpdateProfileLogic) UpdateProfile(r *user.UserProfileRequest) (*userDto.UserDto, error) {
	id := utils.UserIDInt64(l.c)
	if id == 0 {
		return nil, ErrCurrentUserGone
	}

	ctx := l.c.Request.Context()
	current, err := l.svctx.Dao.User.FindEntityByID(ctx, id)
	if err != nil {
		logz.Error("查询当前用户失败", logz.Err(err))
		return nil, fmt.Errorf("更新基本信息失败")
	}
	if current == nil || current.Status != enum.StatusEnabled {
		return nil, ErrCurrentUserGone
	}

	if current.Phone != r.Phone {
		exist, err := l.svctx.Dao.User.FindByPhone(ctx, r.Phone)
		if err != nil {
			logz.Error("查询用户失败", logz.Err(err))
			return nil, fmt.Errorf("更新基本信息失败")
		}
		if exist != nil {
			return nil, fmt.Errorf("手机号已存在")
		}
	}

	extra := current.Extra
	if r.Extra.Avatar != "" {
		extra.Avatar = r.Extra.Avatar
	}

	if err = l.svctx.Dao.User.Update(ctx, nil, &model.User{
		ID:       id,
		Nickname: r.Nickname,
		Phone:    r.Phone,
		Extra:    extra,
	}); err != nil {
		if model.IsNotFound(err) {
			return nil, ErrCurrentUserGone
		}
		if model.IsConstraintError(err) {
			return nil, fmt.Errorf("手机号已存在")
		}
		logz.Error("更新基本信息失败", logz.Err(err))
		return nil, fmt.Errorf("更新基本信息失败")
	}
	if _, err = l.svctx.Dao.User.DelCacheByID(ctx, id); err != nil {
		logz.Error("清理用户缓存失败", logz.Err(err))
		return nil, fmt.Errorf("更新基本信息失败")
	}

	updated, err := l.svctx.Dao.User.FindByID(ctx, id)
	if err != nil {
		logz.Error("查询更新后的用户失败", logz.Err(err))
		return nil, fmt.Errorf("更新基本信息失败")
	}
	if updated == nil {
		return nil, ErrCurrentUserGone
	}
	return updated, nil
}
