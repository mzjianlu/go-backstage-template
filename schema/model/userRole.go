package model

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/mzjianlu/go-databasts/ent_database/fields"
)

// UserRole 用户角色关联实体。
type UserRole struct {
	ent.Schema
}

// Fields 用户角色字段定义。
func (UserRole) Fields() []ent.Field {
	return []ent.Field{
		fields.Snowflake(),
		field.Int64("user_id").
			Immutable().
			Positive().
			Comment("用户"),
		field.Int64("role_id").
			Immutable().
			Positive().
			Comment("角色"),
		fields.CreatedAt(),
	}
}

// Hooks 用户角色创建时写入雪花主键。
func (UserRole) Hooks() []ent.Hook {
	return []ent.Hook{fields.SnowflakeHook()}
}

// Indexes 用户角色索引。
func (UserRole) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("id"),
		index.Fields("user_id", "role_id").
			Unique(),
		index.Fields("user_id"),
		index.Fields("role_id"),
	}
}
