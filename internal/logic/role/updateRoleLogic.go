package role

import (
	"fmt"

	"github.com/mzjianlu/go-backstage-template/common/constant"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/role"
	"github.com/mzjianlu/gokit/convert/typeconv"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// UpdateRoleLogic 更新角色业务。
type UpdateRoleLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewUpdateRoleLogic 创建更新角色逻辑。
func NewUpdateRoleLogic(c httpx.Context, svctx *svc.ServiceContext) *UpdateRoleLogic {
	return &UpdateRoleLogic{c: c, svctx: svctx}
}

// UpdateRole 仅更新角色名称和描述。
func (l *UpdateRoleLogic) UpdateRole(r *role.RoleUpdateRequest) error {
	id := typeconv.ParseInt64(r.ID)
	ctx := l.c.Request.Context()

	role, err := l.svctx.Dao.Role.FindByID(ctx, id)
	if err != nil {
		logz.Error("查询角色失败", logz.Err(err))
		return fmt.Errorf("更新角色失败")
	}
	if role == nil {
		return fmt.Errorf("角色不存在")
	}
	if role.Code == constant.AdminRoleCode {
		return fmt.Errorf("不能编辑ADMIN角色")
	}

	if err = l.svctx.Dao.Role.Update(ctx, nil, &model.Role{
		ID:          id,
		Name:        r.Name,
		Description: r.Description,
	}); err != nil {
		if model.IsNotFound(err) {
			return fmt.Errorf("角色不存在")
		}
		logz.Error("更新角色失败", logz.Err(err))
		return fmt.Errorf("更新角色失败")
	}
	if _, err = l.svctx.Dao.Role.DelCacheByID(ctx, id); err != nil {
		logz.Error("清理角色缓存失败", logz.Err(err))
		return fmt.Errorf("更新角色失败")
	}
	if _, err = l.svctx.Dao.Role.DelCacheByCode(ctx, role.Code); err != nil {
		logz.Error("清理角色缓存失败", logz.Err(err))
		return fmt.Errorf("更新角色失败")
	}
	return nil
}
