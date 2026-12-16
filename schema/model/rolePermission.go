package model

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/index"
	"github.com/mzjianlu/go-databasts/ent_database/fields"
)

// RolePermission 角色权限关联实体。
type RolePermission struct {
	ent.Schema
}

// Fields 角色权限字段定义。
func (RolePermission) Fields() []ent.Field {
	return []ent.Field{
		fields.Snowflake("id", true, "主键"),
		fields.Snowflake("role_id", false, "角色"),
		fields.Snowflake("permission_id", false, "权限"),
		fields.CreatedAt(),
	}
}

// Edges 角色权限关联。
func (RolePermission) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("role", Role.Type).
			Unique().
			Required().
			Immutable().
			Field("role_id"),
		edge.To("permission", Permission.Type).
			Unique().
			Required().
			Immutable().
			Field("permission_id"),
	}
}

// Indexes 角色权限索引。
func (RolePermission) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("id"),
		index.Fields("role_id", "permission_id").
			Unique(),
		index.Fields("role_id"),
		index.Fields("permission_id"),
	}
}
