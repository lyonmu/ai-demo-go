import { MagnifyingGlassIcon } from '@phosphor-icons/react'
import { Input } from 'antd'

export function SidebarSearch({ scope, value, onChange }: {
  scope: '对话' | '项目'
  value: string
  onChange: (value: string) => void
}) {
  const projects = scope === '项目'
  return <div className="chat-sidebar-search">
    <Input aria-label={projects ? '搜索项目' : '搜索对话标题前缀'}
      placeholder={projects ? '搜索项目（名称前缀）' : '搜索对话（标题前缀）'}
      prefix={<MagnifyingGlassIcon aria-hidden />} allowClear maxLength={200}
      value={value} onChange={event => onChange(event.target.value)} />
  </div>
}
