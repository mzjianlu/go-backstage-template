package model

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-databasts/ent_database/fields/snowflake"
	"github.com/mzjianlu/go-databasts/ent_database/fields/time"
)

// LoginLog 登录日志实体。
type LoginLog struct {
	ent.Schema
}

// Fields 登录日志字段定义。
func (LoginLog) Fields() []ent.Field {
	return []ent.Field{
		snowflake.Snowflake(),
		field.Int64("user_id").
			Positive().
			Comment("登录人"),
		field.String("account").
			NotEmpty().
			MaxLen(32).
			Comment("登录人昵称"),
		field.String("ip").
			NotEmpty().
			MaxLen(64).
			Comment("登录IP"),
		field.String("location").
			Default("").
			MaxRuneLen(128).
			Comment("登录地点"),
		field.String("os").
			Default("").
			MaxLen(128).
			Comment("操作系统"),
		field.Int8("status").
			GoType(enum.Status2(0)).
			Comment("登录状态"),
		field.String("message").
			Default("").
			MaxRuneLen(255).
			Comment("操作信息"),
		time.CreatedAt(),
	}
}

// Hooks 登录日志创建时写入雪花主键。
func (LoginLog) Hooks() []ent.Hook {
	return []ent.Hook{snowflake.SnowflakeHook()}
}

// Indexes 登录日志索引。
func (LoginLog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("id"),
		index.Fields("user_id"),
		index.Fields("account"),
		index.Fields("status"),
		index.Fields("created_at"),
	}
}
