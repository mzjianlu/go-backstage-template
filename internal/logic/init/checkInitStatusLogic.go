package init

import (
	"fmt"

	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// CheckInitStatusLogic 检查初始化状态。
type CheckInitStatusLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewCheckInitStatusLogic 创建检查初始化状态逻辑。
func NewCheckInitStatusLogic(c httpx.Context, svctx *svc.ServiceContext) *CheckInitStatusLogic {
	return &CheckInitStatusLogic{c: c, svctx: svctx}
}

// CheckInitStatus 查询是否已有创始人，返回创始人枚举。
func (l *CheckInitStatusLogic) CheckInitStatus() (enum.Founder, error) {
	u, err := l.svctx.Dao.User.FindFounder(l.c.Request.Context())
	if err != nil {
		logz.Error("查询创始人失败", logz.Err(err))
		return 0, fmt.Errorf("检查初始化状态失败")
	}
	if u == nil {
		return enum.FounderNo, nil
	}
	return enum.FounderYes, nil
}
