package model

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/mzjianlu/go-databasts/ent_database/fields/snowflake"
	"github.com/mzjianlu/go-databasts/ent_database/fields/time"
)

// RolePermission 角色权限关联实体。
type RolePermission struct {
	ent.Schema
}

// Fields 角色权限字段定义。
func (RolePermission) Fields() []ent.Field {
	return []ent.Field{
		snowflake.Snowflake(),
		field.Int64("role_id").
			Immutable().
			Positive().
			Comment("角色"),
		field.Int64("permission_id").
			Immutable().
			Positive().
			Comment("权限"),
		time.CreatedAt(),
	}
}

// Hooks 角色权限创建时写入雪花主键。
func (RolePermission) Hooks() []ent.Hook {
	return []ent.Hook{snowflake.SnowflakeHook()}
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
