package model

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-databasts/ent_database/fields/snowflake"
	"github.com/mzjianlu/go-databasts/ent_database/fields/time"
)

// File 文件实体，字段对应汤圆本地上传结果。
type File struct {
	ent.Schema
}

// Fields 文件字段定义。
func (File) Fields() []ent.Field {
	return []ent.Field{
		snowflake.Snowflake(),
		field.Int64("operator_id").
			Immutable().
			Positive().
			Comment("操作者"),
		field.Int8("type").
			GoType(enum.UploadType(0)).
			Default(int8(enum.UploadTypeLocal)).
			Comment("类型"),
		field.String("name").
			Unique().
			NotEmpty().
			MaxLen(255).
			Comment("文件名"),
		field.String("orig_name").
			NotEmpty().
			MaxLen(255).
			Comment("原始文件名"),
		field.String("path").
			Unique().
			NotEmpty().
			MaxLen(512).
			Comment("路径"),
		field.Int64("size").
			NonNegative().
			Comment("大小"),
		field.String("ext").
			MaxLen(32).
			Default("").
			Comment("后缀"),
		time.CreatedAt(),
	}
}

// Hooks 文件创建时写入雪花主键。
func (File) Hooks() []ent.Hook {
	return []ent.Hook{snowflake.SnowflakeHook()}
}

// Indexes 文件索引。
func (File) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("id"),
		index.Fields("operator_id"),
		index.Fields("type"),
		index.Fields("name"),
		index.Fields("path"),
	}
}
