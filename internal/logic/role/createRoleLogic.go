package role

import (
	"fmt"

	roleDto "github.com/mzjianlu/go-backstage-template/internal/dto/role"
	roleMapper "github.com/mzjianlu/go-backstage-template/internal/mapper/role"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/role"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// CreateRoleLogic 创建角色业务。
type CreateRoleLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewCreateRoleLogic 创建创建角色逻辑。
func NewCreateRoleLogic(c httpx.Context, svctx *svc.ServiceContext) *CreateRoleLogic {
	return &CreateRoleLogic{c: c, svctx: svctx}
}

// CreateRole 创建角色，默认启用。
func (l *CreateRoleLogic) CreateRole(r *role.RoleCreateRequest) (*roleDto.RoleDto, error) {
	ctx := l.c.Request.Context()
	exist, err := l.svctx.Dao.Role.FindByCode(ctx, r.Code)
	if err != nil {
		logz.Error("查询角色失败", logz.Err(err))
		return nil, fmt.Errorf("创建角色失败")
	}
	if exist != nil {
		return nil, fmt.Errorf("角色编码已存在")
	}

	created, err := l.svctx.Dao.Role.Create(ctx, nil, &model.Role{
		Name:        r.Name,
		Code:        r.Code,
		Description: r.Description,
	})
	if err != nil {
		if model.IsConstraintError(err) {
			return nil, fmt.Errorf("角色编码已存在")
		}
		logz.Error("创建角色失败", logz.Err(err))
		return nil, fmt.Errorf("创建角色失败")
	}
	out := roleMapper.RoleConverDto(created, nil)
	return &out, nil
}
