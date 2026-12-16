package model

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/index"
	"github.com/mzjianlu/go-databasts/ent_database/fields"
)

// RoleMenu 角色菜单关联实体。
type RoleMenu struct {
	ent.Schema
}

// Fields 角色菜单字段定义。
func (RoleMenu) Fields() []ent.Field {
	return []ent.Field{
		fields.Snowflake("id", true, "主键"),
		fields.Snowflake("role_id", false, "角色"),
		fields.Snowflake("menu_id", false, "菜单"),
		fields.CreatedAt(),
	}
}

// Edges 角色菜单关联。
func (RoleMenu) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("role", Role.Type).
			Unique().
			Required().
			Immutable().
			Field("role_id"),
		edge.To("menu", Menu.Type).
			Unique().
			Required().
			Immutable().
			Field("menu_id"),
	}
}

// Indexes 角色菜单索引。
func (RoleMenu) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("id"),
		index.Fields("role_id", "menu_id").
			Unique(),
		index.Fields("role_id"),
		index.Fields("menu_id"),
	}
}
