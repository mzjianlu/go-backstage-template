package operationLog

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	operationLogDto "github.com/mzjianlu/go-backstage-template/internal/dto/operationLog"
	operationLogMapper "github.com/mzjianlu/go-backstage-template/internal/mapper/operationLog"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	operationLogModel "github.com/mzjianlu/go-backstage-template/internal/model/operationlog"
	"github.com/mzjianlu/go-backstage-template/internal/types/req/operationLog"
	"github.com/mzjianlu/go-redis/client"
)

// Dao 操作日志表数据访问。
type Dao struct {
	client   *model.Client
	rdb      *client.Cache
	cacheKey string
	expire   time.Duration
}

// New 创建操作日志 Dao。
func New(client *model.Client, rdb *client.Cache, keyPrefix string) *Dao {
	return &Dao{
		client:   client,
		rdb:      rdb,
		cacheKey: keyPrefix + "OperationLog:",
		expire:   time.Hour,
	}
}

func (d *Dao) db(tx *model.Tx) *model.Client {
	if tx != nil {
		return tx.Client()
	}
	return d.client
}

// Create 写入一条操作日志。返回创建后的实体。tx 为空时直接使用 client。
func (d *Dao) Create(ctx context.Context, tx *model.Tx, row *model.OperationLog) (*model.OperationLog, error) {
	return d.db(tx).OperationLog.Create().
		SetOperatorID(row.OperatorID).
		SetNickname(row.Nickname).
		SetModule(row.Module).
		SetIP(row.IP).
		SetLocation(row.Location).
		SetStatus(row.Status).
		Save(ctx)
}

// Page 分页查询操作日志。operatorID 为 0 时查全部。没有行时返回空切片。
func (d *Dao) Page(ctx context.Context, operatorID int64, pageReq *operationLog.OperationLogPageRequest) ([]operationLogDto.OperationLogDto, int, error) {
	q := d.client.OperationLog.Query()
	if operatorID > 0 {
		q = q.Where(operationLogModel.OperatorIDEQ(operatorID))
	}
	total, err := q.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []operationLogDto.OperationLogDto{}, 0, nil
	}
	rows, err := q.
		Order(operationLogModel.ByCreatedAt(sql.OrderDesc()), operationLogModel.ByID(sql.OrderDesc())).
		Limit(pageReq.Size).
		Offset(pageReq.Offset()).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	if len(rows) == 0 {
		return []operationLogDto.OperationLogDto{}, total, nil
	}

	items := make([]operationLogDto.OperationLogDto, 0, len(rows))
	for _, row := range rows {
		items = append(items, operationLogMapper.OperationLogConverDto(row))
	}
	return items, total, nil
}
