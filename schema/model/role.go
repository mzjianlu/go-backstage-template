package model

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/mzjianlu/go-databasts/ent_database/fields"
	"github.com/mzjianlu/go-backstage-template/common/enum"
)

// Role 角色实体。
type Role struct {
	ent.Schema
}

// Fields 角色字段定义。
func (Role) Fields() []ent.Field {
	return []ent.Field{
		fields.Snowflake("id", true, "主键"),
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
		fields.CreatedAt(),
		fields.UpdatedAt(),
		fields.Version(),
	}
}

// Hooks 角色更新时校验乐观锁。
func (Role) Hooks() []ent.Hook {
	return []ent.Hook{fields.VersionHook()}
}

// Edges 角色关联。
func (Role) Edges() []ent.Edge {
	return nil
}

// Indexes 角色索引。
func (Role) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("id"),
		index.Fields("code"),
	}
}
