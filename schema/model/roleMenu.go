package model

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/mzjianlu/go-databasts/ent_database/fields/snowflake"
	"github.com/mzjianlu/go-databasts/ent_database/fields/time"
)

// RoleMenu 角色菜单关联实体。
type RoleMenu struct {
	ent.Schema
}

// Fields 角色菜单字段定义。
func (RoleMenu) Fields() []ent.Field {
	return []ent.Field{
		snowflake.Snowflake(),
		field.Int64("role_id").
			Immutable().
			Positive().
			Comment("角色"),
		field.Int64("menu_id").
			Immutable().
			Positive().
			Comment("菜单"),
		time.CreatedAt(),
	}
}

// Hooks 角色菜单创建时写入雪花主键。
func (RoleMenu) Hooks() []ent.Hook {
	return []ent.Hook{snowflake.SnowflakeHook()}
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
