package model

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-databasts/ent_database/fields/snowflake"
	"github.com/mzjianlu/go-databasts/ent_database/fields/time"
)

// OperationLog 操作日志实体。
type OperationLog struct {
	ent.Schema
}

// Fields 操作日志字段定义。
func (OperationLog) Fields() []ent.Field {
	return []ent.Field{
		snowflake.Snowflake(),
		field.Int64("operator_id").
			Positive().
			Comment("操作人"),
		field.String("nickname").
			NotEmpty().
			MinRuneLen(2).
			MaxRuneLen(5).
			Comment("操作人昵称"),
		field.String("module").
			NotEmpty().
			MaxRuneLen(32).
			Comment("操作模块"),
		field.String("ip").
			NotEmpty().
			MaxLen(64).
			Comment("操作IP"),
		field.String("location").
			Default("").
			MaxRuneLen(128).
			Comment("操作地点"),
		field.Int8("status").
			GoType(enum.Status3(0)).
			Comment("操作状态"),
		time.CreatedAt(),
	}
}

// Hooks 操作日志创建时写入雪花主键。
func (OperationLog) Hooks() []ent.Hook {
	return []ent.Hook{snowflake.SnowflakeHook()}
}

// Indexes 操作日志索引。
func (OperationLog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("id"),
		index.Fields("operator_id"),
		index.Fields("nickname"),
		index.Fields("module"),
		index.Fields("status"),
		index.Fields("created_at"),
	}
}
