package init

import (
	"fmt"

	"github.com/mzjianlu/go-backstage-template/common/constant"
	"github.com/mzjianlu/go-backstage-template/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/dto"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	initreq "github.com/mzjianlu/go-backstage-template/internal/types/req/init"
	database "github.com/mzjianlu/go-databasts/ent_database"
	"github.com/mzjianlu/gokit/convert/typeconv"
	"github.com/mzjianlu/gokit/crypto/argon2"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// CreateInitLogic 创建创始人。
type CreateInitLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewCreateInitLogic 创建初始化逻辑。
func NewCreateInitLogic(c httpx.Context, svctx *svc.ServiceContext) *CreateInitLogic {
	return &CreateInitLogic{c: c, svctx: svctx}
}

// CreateInit 创建创始人并关联超管角色。已有创始人时拒绝。
func (l *CreateInitLogic) CreateInit(r *initreq.CreateRequest) (*dto.FounderDto, error) {
	ctx := l.c.Request.Context()
	founder, err := l.svctx.Dao.User.FindFounder(ctx)
	if err != nil {
		logz.Error("查询创始人失败", logz.Err(err))
		return nil, fmt.Errorf("初始化失败")
	}
	if founder != nil {
		return nil, fmt.Errorf("已完成初始化")
	}

	exist, err := l.svctx.Dao.User.FindByPhone(ctx, r.Phone)
	if err != nil {
		logz.Error("查询手机号失败", logz.Err(err))
		return nil, fmt.Errorf("初始化失败")
	}
	if exist != nil {
		return nil, fmt.Errorf("手机号已存在")
	}

	role, err := l.svctx.Dao.Role.FindByCode(ctx, constant.AdminRoleCode)
	if err != nil {
		logz.Error("查询超管角色失败", logz.Err(err))
		return nil, fmt.Errorf("初始化失败")
	}
	if role == nil {
		return nil, fmt.Errorf("未找到超管角色")
	}

	hash, err := argon2.Hash(constant.DefaultPassword)
	if err != nil {
		logz.Error("加密创始人密码失败", logz.Err(err))
		return nil, fmt.Errorf("初始化失败")
	}

	row := &model.User{
		ID:       l.svctx.Snowflake.NextID(),
		Phone:    r.Phone,
		Nickname: r.Nickname,
		Password: hash,
		Founder:  enum.FounderYes,
	}
	err = database.Transaction(ctx, l.svctx.DB.Client, func(tx *model.Tx) error {
		return l.svctx.Dao.User.Create(ctx, tx, row, []int64{typeconv.ParseInt64(role.ID)}, []int64{l.svctx.Snowflake.NextID()})
	})
	if err != nil {
		if model.IsConstraintError(err) {
			return nil, fmt.Errorf("手机号已存在")
		}
		logz.Error("创建创始人失败", logz.Err(err))
		return nil, fmt.Errorf("初始化失败")
	}

	return &dto.FounderDto{
		ID:       typeconv.FormatInt64(row.ID),
		Nickname: row.Nickname,
		Phone:    row.Phone,
	}, nil
}
