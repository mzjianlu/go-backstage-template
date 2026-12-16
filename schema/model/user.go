package model

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/mzjianlu/go-databasts/ent_database/fields"
	"github.com/mzjianlu/go-backstage-template/common/enum"
	"github.com/mzjianlu/go-backstage-template/common/types"
)

// User 用户实体。
type User struct {
	ent.Schema
}

// Fields 用户字段定义。
func (User) Fields() []ent.Field {
	return []ent.Field{
		fields.Snowflake("id", true, "主键"),
		field.String("password").
			Sensitive().
			NotEmpty().
			MaxLen(128).
			Comment("密码"),
		field.String("nickname").
			NotEmpty().
			MinRuneLen(2).
			MaxRuneLen(5).
			Comment("昵称"),
		fields.JSON("extra", types.UserExtra{}, true, "其他信息"),
		field.String("phone").
			Unique().
			NotEmpty().
			MaxLen(32).
			Comment("手机号"),
		field.Int8("status").
			GoType(enum.Status(0)).
			Default(int8(enum.StatusEnabled)).
			Comment("状态"),
		field.Int8("founder").
			GoType(enum.Founder(0)).
			Default(int8(enum.FounderNo)).
			Comment("创始人"),
		fields.CreatedAt(),
		fields.UpdatedAt(),
		fields.Version(),
	}
}

// Hooks 用户更新时校验乐观锁。
func (User) Hooks() []ent.Hook {
	return []ent.Hook{fields.VersionHook()}
}

// Edges 用户关联。
func (User) Edges() []ent.Edge {
	return nil
}

// Indexes 用户索引。
func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("id"),
		index.Fields("phone"),
	}
}
