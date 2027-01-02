package model

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-databasts/ent_database/fields/lock"
	"github.com/mzjianlu/go-databasts/ent_database/fields/snowflake"
	"github.com/mzjianlu/go-databasts/ent_database/fields/time"
)

// Role 角色实体。
type Role struct {
	ent.Schema
}

// Fields 角色字段定义。
func (Role) Fields() []ent.Field {
	return []ent.Field{
		snowflake.Snowflake(),
		field.String("name").
			NotEmpty().
			MaxLen(64).
			Comment("名称"),
		field.String("code").
			Unique().
			NotEmpty().
			MaxLen(64).
			Comment("编码"),
		field.String("description").
			Optional().
			MaxLen(255).
			Comment("描述"),
		field.Int8("status").
			GoType(enum.Status(0)).
			Default(int8(enum.StatusEnabled)).
			Comment("状态"),
		field.Int8("builtin").
			GoType(enum.Founder(0)).
			Default(int8(enum.FounderNo)).
			Comment("系统默认"),
		time.CreatedAt(),
		time.UpdatedAt(),
		lock.Optimistic(),
	}
}

// Hooks 角色创建时写入雪花主键，更新时校验乐观锁。
func (Role) Hooks() []ent.Hook {
	return []ent.Hook{snowflake.SnowflakeHook(), lock.OptimisticHook()}
}

// Indexes 角色索引。
func (Role) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("id"),
		index.Fields("code"),
	}
}
