import { Drawer } from 'antd'
import { SkillManager } from './SkillManager'

export function ProjectSkillsDrawer({ projectId, projectName, onClose }: {
  projectId: string
  projectName?: string
  onClose: () => void
}) {
  const title = projectName ? `项目 Skill · ${projectName}` : '项目 Skill'
  return <Drawer title={title} placement="right" size={540} styles={{ wrapper: { maxWidth: '100vw' } }} open onClose={onClose}>
    <SkillManager projectId={projectId} />
  </Drawer>
}
