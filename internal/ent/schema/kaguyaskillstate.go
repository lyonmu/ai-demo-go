package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type KaguyaSkillState struct{ ent.Schema }

func (KaguyaSkillState) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").MaxLen(43).Immutable(),
		field.Enum("source").Values("project", "user", "shared").Immutable(),
		field.String("project_id").Default("").MaxLen(64).Immutable(),
		field.String("workspace_key").Default("").MaxLen(64).Immutable(),
		field.String("relative_dir").NotEmpty().Immutable(),
		field.Bool("enabled").Default(false),
	}
}

func (KaguyaSkillState) Indexes() []ent.Index {
	return []ent.Index{index.Fields("source", "project_id", "workspace_key", "relative_dir").Unique()}
}

func (KaguyaSkillState) Annotations() []schema.Annotation {
	return chatHistoryAnnotations("kaguya_skill_state", "Skill 启停状态")
}
