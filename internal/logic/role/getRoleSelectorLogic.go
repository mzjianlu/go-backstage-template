package role

import (
	"fmt"

	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/resp"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// GetRoleSelectorLogic 获取角色选择器业务。
type GetRoleSelectorLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewGetRoleSelectorLogic 创建获取角色选择器逻辑。
func NewGetRoleSelectorLogic(c httpx.Context, svctx *svc.ServiceContext) *GetRoleSelectorLogic {
	return &GetRoleSelectorLogic{c: c, svctx: svctx}
}

// GetRoleSelector 获取全部角色选择器列表。
func (l *GetRoleSelectorLogic) GetRoleSelector() ([]resp.Option[string], error) {
	items, err := l.svctx.Dao.Role.Selector(l.c.Request.Context())
	if err != nil {
		logz.Error("查询角色选择器失败", logz.Err(err))
		return nil, fmt.Errorf("获取角色选择器失败")
	}
	if items == nil {
		items = []resp.Option[string]{}
	}
	return items, nil
}
