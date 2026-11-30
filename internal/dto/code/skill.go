package code

var (
	SkillFailure         = Response{Code: 109000, Message: "Skill 操作失败，请检查目录和权限"}
	SkillNotFound        = Response{Code: 109001, Message: "Skill 或会话不存在"}
	SkillInvalid         = Response{Code: 109002, Message: "Skill 参数或文件格式无效，请检查 SKILL.md"}
	SkillConflict        = Response{Code: 109003, Message: "Skill 已变更或目标已存在，请刷新后重试"}
	SkillReadOnly        = Response{Code: 109004, Message: "该 Skill 来源只允许预览、启停和复制"}
	SkillQuotaExceeded   = Response{Code: 109005, Message: "Skill 包超过文件数或大小限制"}
	SkillRemovalFailed   = Response{Code: 109006, Message: "Skill 已停用，但删除失败，请刷新后重试"}
	SkillSelectionFailed = Response{Code: 109007, Message: "本轮选择的 Skill 已不可用，请重新选择"}
)
