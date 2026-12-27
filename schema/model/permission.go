package model

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/common/types"
	"github.com/mzjianlu/go-databasts/ent_database/fields"
)

// Permission 权限实体，用于后端接口鉴权（非菜单）。
type Permission struct {
	ent.Schema
}

// Fields 权限字段定义。
func (Permission) Fields() []ent.Field {
	return []ent.Field{
		fields.Snowflake(),
		field.String("code").
			Unique().
			NotEmpty().
			MaxLen(128).
			Comment("编码"),
		field.String("name").
			NotEmpty().
			MaxLen(128).
			Comment("名称"),
		field.JSON("resources", []types.PermissionResource{}).
			SchemaType(fields.JSONSchemaTypes).
			Default([]types.PermissionResource{}).
			Comment("资源"),
		field.Int8("status").
			GoType(enum.Status(0)).
			Default(int8(enum.StatusEnabled)).
			Comment("状态"),
		fields.CreatedAt(),
		fields.UpdatedAt(),
		fields.Version(),
	}
}

// Hooks 权限创建时写入雪花主键，更新时校验乐观锁。
func (Permission) Hooks() []ent.Hook {
	return []ent.Hook{fields.SnowflakeHook(), fields.VersionHook()}
}

// Indexes 权限索引。
func (Permission) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("id"),
		index.Fields("code"),
	}
}
