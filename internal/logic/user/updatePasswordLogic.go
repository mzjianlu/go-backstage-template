package user

import (
	"fmt"

	"github.com/mzjianlu/gokit/crypto/argon2"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/user"
	"github.com/mzjianlu/go-backstage-template/internal/utils"
)

// UpdatePasswordLogic 修改当前用户密码。
type UpdatePasswordLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewUpdatePasswordLogic 创建修改密码逻辑。
func NewUpdatePasswordLogic(c httpx.Context, svctx *svc.ServiceContext) *UpdatePasswordLogic {
	return &UpdatePasswordLogic{c: c, svctx: svctx}
}

// UpdatePassword 校验旧密码后更新当前登录用户的密码。
func (l *UpdatePasswordLogic) UpdatePassword(r *user.UserPasswordRequest) error {
	id := utils.UserIDInt64(l.c)
	if id == 0 {
		return ErrCurrentUserGone
	}
	if r.NewPassword == r.OldPassword {
		return fmt.Errorf("新密码不能与旧密码相同")
	}

	ctx := l.c.Request.Context()
	current, err := l.svctx.Dao.User.FindEntityByID(ctx, id)
	if err != nil {
		logz.Error("查询当前用户失败", logz.Err(err))
		return fmt.Errorf("修改密码失败")
	}
	if current == nil || current.Status != enum.StatusEnabled {
		return ErrCurrentUserGone
	}

	ok, err := argon2.Verify(r.OldPassword, current.Password)
	if err != nil {
		logz.Error("校验旧密码失败", logz.Err(err))
		return fmt.Errorf("修改密码失败")
	}
	if !ok {
		return fmt.Errorf("旧密码不正确")
	}

	hash, err := argon2.Hash(r.NewPassword)
	if err != nil {
		logz.Error("加密新密码失败", logz.Err(err))
		return fmt.Errorf("修改密码失败")
	}
	if err = l.svctx.Dao.User.UpdatePassword(ctx, nil, id, hash); err != nil {
		logz.Error("修改密码失败", logz.Err(err))
		return fmt.Errorf("修改密码失败")
	}
	if _, err = l.svctx.Dao.User.DelCacheByID(ctx, id); err != nil {
		logz.Error("清理用户缓存失败", logz.Err(err))
		return fmt.Errorf("修改密码失败")
	}
	if err = l.svctx.Cache.DeleteUserToken(ctx, id); err != nil {
		logz.Error("清理用户令牌失败", logz.Err(err))
		return fmt.Errorf("修改密码失败")
	}
	return nil
}
