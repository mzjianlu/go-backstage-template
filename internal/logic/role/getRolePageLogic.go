package role

import (
	"fmt"

	roleDto "github.com/mzjianlu/go-backstage-template/internal/dto/role"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/role"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// GetRolePageLogic 获取角色分页业务。
type GetRolePageLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewGetRolePageLogic 创建获取角色分页逻辑。
func NewGetRolePageLogic(c httpx.Context, svctx *svc.ServiceContext) *GetRolePageLogic {
	return &GetRolePageLogic{c: c, svctx: svctx}
}

// GetRolePage 分页获取角色。
func (l *GetRolePageLogic) GetRolePage(pageReq *role.RolePageRequest) (*httpx.Page[roleDto.RoleDto], error) {
	items, total, err := l.svctx.Dao.Role.Page(l.c.Request.Context(), pageReq)
	if err != nil {
		logz.Error("查询角色分页失败", logz.Err(err))
		return nil, fmt.Errorf("获取角色分页失败")
	}

	records := make([]*roleDto.RoleDto, 0, len(items))
	for i := range items {
		records = append(records, &items[i])
	}

	return &httpx.Page[roleDto.RoleDto]{
		Current: pageReq.Current,
		Size:    pageReq.Size,
		Total:   total,
		Records: records,
		HasMore: pageReq.Current*pageReq.Size < total,
	}, nil
}
