package operate

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/mzjianlu/go-backstage-template/internal/model"
)

// SQL 执行 selector 并把结果扫描进切片。没有行时返回空切片。
func SQL[T any](ctx context.Context, client *model.Client, selector *sql.Selector) ([]T, error) {
	query, args := selector.Query()
	rows := &sql.Rows{}
	if err := client.QueryRows(ctx, query, args, rows); err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []T
	if err := sql.ScanSlice(rows, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = []T{}
	}
	return out, nil
}
