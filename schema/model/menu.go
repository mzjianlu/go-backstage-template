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

// Menu 菜单实体。
type Menu struct {
	ent.Schema
}

// Fields 菜单字段定义。
func (Menu) Fields() []ent.Field {
	return []ent.Field{
		snowflake.Snowflake(),
		field.Int64("parent_id").
			Default(0).
			Comment("父级"),
		field.String("name").
			NotEmpty().
			MaxLen(128).
			Comment("名称"),
		field.Int8("type").
			GoType(enum.MenuType(0)).
			Comment("类型"),
		field.String("path").
			Optional().
			MaxLen(255).
			Comment("路径"),
		field.String("permission_code").
			Optional().
			MaxLen(128).
			Comment("权限编码"),
		field.Int("sort").
			Default(0).
			Comment("排序"),
		field.Int8("status").
			GoType(enum.Status(0)).
			Default(int8(enum.StatusEnabled)).
			Comment("状态"),
		time.CreatedAt(),
		time.UpdatedAt(),
		lock.Optimistic(),
	}
}

// Hooks 菜单创建时写入雪花主键，更新时校验乐观锁。
func (Menu) Hooks() []ent.Hook {
	return []ent.Hook{snowflake.SnowflakeHook(), lock.OptimisticHook()}
}

// Indexes 菜单索引。
func (Menu) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("id"),
		index.Fields("parent_id"),
		index.Fields("status"),
	}
}
