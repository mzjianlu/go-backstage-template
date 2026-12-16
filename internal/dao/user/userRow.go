package user

import (
	"time"

	"github.com/mzjianlu/go-backstage-template/common/types"
)

// userPageRow 用户分页行，含 left join 出来的角色。
type userPageRow struct {
	ID        int64           `sql:"id"`
	Nickname  string          `sql:"nickname"`
	Extra     types.UserExtra `sql:"extra"`
	Phone     string          `sql:"phone"`
	Status    int64           `sql:"status"`
	Founder   int64           `sql:"founder"`
	CreatedAt time.Time       `sql:"created_at"`
	RoleID    int64           `sql:"role_id"`
	RoleCode  string          `sql:"role_code"`
}
