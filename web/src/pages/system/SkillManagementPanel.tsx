import { Card, Typography } from 'antd'
import { SkillManager } from '../../features/skills/SkillManager'

export function SkillManagementPanel() {
  return <div className="mx-auto w-full max-w-[1480px] px-6 pt-4 pb-8 max-[620px]:px-3.5">
    <div className="mb-4">
      <h2 className="m-0 text-[22px] font-medium text-k-text">Skill 管理</h2>
      <Typography.Text type="secondary">管理普通会话和项目会话共用的 Skill。</Typography.Text>
    </div>
    <Card><SkillManager /></Card>
  </div>
}
