package model

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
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
		fields.Snowflake("id", true, "主键"),
		fields.Snowflake("user_id", false, "用户"),
		fields.Snowflake("role_id", false, "角色"),
		fields.CreatedAt(),
	}
}

// Edges 用户角色关联。
func (UserRole) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("user", User.Type).
			Unique().
			Required().
			Immutable().
			Field("user_id"),
		edge.To("role", Role.Type).
			Unique().
			Required().
			Immutable().
			Field("role_id"),
	}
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
