package user

import (
	"fmt"
	"strconv"

	"github.com/mzjianlu/go-backstage-template/internal/common/constant"
	userDto "github.com/mzjianlu/go-backstage-template/internal/dto/user"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/user"
	database "github.com/mzjianlu/go-databasts/ent_database"
	"github.com/mzjianlu/go-databasts/snowflake"
	"github.com/mzjianlu/gokit/crypto/argon2"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// CreateUserLogic 创建用户业务。
type CreateUserLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewCreateUserLogic 创建创建用户逻辑。
func NewCreateUserLogic(c httpx.Context, svctx *svc.ServiceContext) *CreateUserLogic {
	return &CreateUserLogic{c: c, svctx: svctx}
}

// CreateUser 创建用户，默认启用，密码为默认初始密码。
func (l *CreateUserLogic) CreateUser(r *user.UserCreateRequest) (*userDto.UserDto, error) {
	ctx := l.c.Request.Context()
	exist, err := l.svctx.Dao.User.FindByPhone(ctx, r.Phone)
	if err != nil {
		logz.Error("查询用户失败", logz.Err(err))
		return nil, fmt.Errorf("创建用户失败")
	}
	if exist != nil {
		return nil, fmt.Errorf("手机号已存在")
	}

	roleIDs := uniqueRoleIDs(r.Roles)
	if len(roleIDs) > 0 {
		n, err := l.svctx.Dao.Role.CountByIDs(ctx, roleIDs)
		if err != nil {
			logz.Error("查询角色失败", logz.Err(err))
			return nil, fmt.Errorf("创建用户失败")
		}
		if n != len(roleIDs) {
			return nil, fmt.Errorf("角色不存在")
		}
	}

	hash, err := argon2.Hash(constant.DefaultPassword)
	if err != nil {
		logz.Error("加密用户密码失败", logz.Err(err))
		return nil, fmt.Errorf("创建用户失败")
	}

	assocIDs := make([]int64, len(roleIDs))
	for i := range roleIDs {
		assocIDs[i] = snowflake.NextID()
	}

	row := &model.User{
		ID:       snowflake.NextID(),
		Phone:    r.Phone,
		Nickname: r.Nickname,
		Password: hash,
	}
	err = database.Transaction(ctx, l.svctx.DB.Client, func(tx *model.Tx) error {
		return l.svctx.Dao.User.Create(ctx, tx, row, roleIDs, assocIDs)
	})
	if err != nil {
		if model.IsConstraintError(err) {
			return nil, fmt.Errorf("手机号已存在")
		}
		logz.Error("创建用户失败", logz.Err(err))
		return nil, fmt.Errorf("创建用户失败")
	}
	created, err := l.svctx.Dao.User.FindByID(ctx, row.ID)
	if err != nil {
		logz.Error("查询新建用户失败", logz.Err(err))
		return nil, fmt.Errorf("创建用户失败")
	}
	return created, nil
}

func uniqueRoleIDs(ids []string) []int64 {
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
