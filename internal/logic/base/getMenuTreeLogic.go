package base

import (
	"fmt"

	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
	"github.com/mzjianlu/go-backstage-template/internal/dto"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
)

// GetMenuTreeLogic 获取菜单树业务。
type GetMenuTreeLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewGetMenuTreeLogic 创建获取菜单树逻辑。
func NewGetMenuTreeLogic(c httpx.Context, svctx *svc.ServiceContext) *GetMenuTreeLogic {
	return &GetMenuTreeLogic{c: c, svctx: svctx}
}

// GetMenuTree 获取全部启用菜单树。
func (l *GetMenuTreeLogic) GetMenuTree() ([]dto.MenuDto, error) {
	tree, err := l.svctx.Dao.Menu.GetTree(l.c.Request.Context())
	if err != nil {
		logz.Error("查询菜单树失败", logz.Err(err))
		return nil, fmt.Errorf("获取菜单树失败")
	}
	return tree, nil
}
