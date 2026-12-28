package loginLog

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	loginLogDto "github.com/mzjianlu/go-backstage-template/internal/dto/loginLog"
	loginLogMapper "github.com/mzjianlu/go-backstage-template/internal/mapper/loginLog"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	loginLogModel "github.com/mzjianlu/go-backstage-template/internal/model/loginlog"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/loginLog"
	"github.com/mzjianlu/go-redis/client"
)

// Dao 登录日志表数据访问。
type Dao struct {
	client   *model.Client
	rdb      *client.Cache
	cacheKey string
	expire   time.Duration
}

// New 创建登录日志 Dao。
func New(client *model.Client, rdb *client.Cache, keyPrefix string) *Dao {
	return &Dao{
		client:   client,
		rdb:      rdb,
		cacheKey: keyPrefix + "LoginLog:",
		expire:   time.Hour,
	}
}

func (d *Dao) db(tx *model.Tx) *model.Client {
	if tx != nil {
		return tx.Client()
	}
	return d.client
}

// Create 写入一条登录日志。返回创建后的实体。tx 为空时直接使用 client。
func (d *Dao) Create(ctx context.Context, tx *model.Tx, row *model.LoginLog) (*model.LoginLog, error) {
	return d.db(tx).LoginLog.Create().
		SetUserID(row.UserID).
		SetAccount(row.Account).
		SetIP(row.IP).
		SetLocation(row.Location).
		SetOs(row.Os).
		SetStatus(row.Status).
		SetMessage(row.Message).
		Save(ctx)
}

// Page 分页查询登录日志。userID 为 0 时查全部。没有行时返回空切片。
func (d *Dao) Page(ctx context.Context, userID int64, pageReq *loginLog.LoginLogPageRequest) ([]loginLogDto.LoginLogDto, int, error) {
	q := d.client.LoginLog.Query()
	if userID > 0 {
		q = q.Where(loginLogModel.UserIDEQ(userID))
	}
	total, err := q.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []loginLogDto.LoginLogDto{}, 0, nil
	}
	rows, err := q.
		Order(loginLogModel.ByCreatedAt(sql.OrderDesc()), loginLogModel.ByID(sql.OrderDesc())).
		Limit(pageReq.Size).
		Offset(pageReq.Offset()).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	if len(rows) == 0 {
		return []loginLogDto.LoginLogDto{}, total, nil
	}

	items := make([]loginLogDto.LoginLogDto, 0, len(rows))
	for _, row := range rows {
		items = append(items, loginLogMapper.LoginLogConverDto(row))
	}
	return items, total, nil
}
