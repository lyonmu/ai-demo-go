import { useState, type PropsWithChildren } from 'react'
import { ChartBarIcon, DatabaseIcon, ListIcon, RobotIcon, SidebarSimpleIcon, SlidersHorizontalIcon } from '@phosphor-icons/react'
import { Button, Drawer, Layout, Menu } from 'antd'
import { MEMORY_ENABLED } from '../../app/features'
import type { ColorMode } from '../../app/colorMode'
import { CommandBar } from './CommandBar'
import { CommandBarContext } from './commandBarContext'

const { Content, Sider } = Layout
const configurationItems = [
  { key: 'ai-providers', icon: <RobotIcon aria-hidden />, label: 'AI 配置' },
  { key: 'system-info', icon: <SlidersHorizontalIcon aria-hidden />, label: '系统配置' },
  ...(MEMORY_ENABLED ? [{ key: 'memory', icon: <DatabaseIcon aria-hidden />, label: '长期记忆' }] : []),
  { key: 'token-usage', icon: <ChartBarIcon aria-hidden />, label: '用量分析' },
]

export type SystemPage = 'chat' | 'ai-providers' | 'system-info' | 'token-usage' | 'memory'

interface AppLayoutProps extends PropsWithChildren {
  colorMode: ColorMode
  currentPage: SystemPage
  onPageChange: (page: SystemPage) => void
  onToggleColorMode: () => void
}

export function AppLayout({ children, colorMode, currentPage, onPageChange, onToggleColorMode }: AppLayoutProps) {
  const isDark = colorMode === 'dark'
  const isChat = currentPage === 'chat'
  const [actionsCollapsed, setActionsCollapsed] = useState(false)
  const [systemCollapsed, setSystemCollapsed] = useState(false)
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false)

  function selectPage({ key }: { key: string }) {
    setMobileMenuOpen(false)
    onPageChange(key as SystemPage)
  }

  return <CommandBarContext.Provider value={{
    isDark, isChat, collapsed: actionsCollapsed,
    toggleCollapsed: () => setActionsCollapsed(value => !value),
    onChat: () => { setMobileMenuOpen(false); onPageChange('chat') },
    onSettings: () => onPageChange('ai-providers'),
    onToggleColorMode,
  }}>
    <Layout className="h-svh w-full overflow-hidden bg-k-canvas">
      {isChat ? <Content className="min-h-0 min-w-0">{children}</Content> : <>
        <CommandBar>
          <Button className="command-desktop-toggle" type="text" aria-label={systemCollapsed ? '展开系统菜单' : '收起系统菜单'} aria-expanded={!systemCollapsed}
            icon={<SidebarSimpleIcon aria-hidden />} onClick={() => setSystemCollapsed(value => !value)} />
          <Button className="command-mobile-toggle" type="text" aria-label="打开系统菜单" aria-expanded={mobileMenuOpen}
            icon={<ListIcon aria-hidden />} onClick={() => setMobileMenuOpen(true)} />
        </CommandBar>
        <Layout className="min-h-0 min-w-0 flex-1 bg-k-canvas" hasSider>
          <Sider className="lunar-navigation border-r border-k-border bg-k-panel! max-[760px]:hidden!" theme={isDark ? 'dark' : 'light'}
            width={216} collapsed={systemCollapsed} collapsedWidth={0} trigger={null}>
            <nav className="px-3 py-4" aria-label="偏好与配置">
              <h2 className="mb-2 px-2 text-[13px] font-semibold text-k-text">偏好与配置</h2>
              <Menu className="border-0! bg-transparent!" items={configurationItems} mode="inline" onClick={selectPage} selectedKeys={[currentPage]} theme={isDark ? 'dark' : 'light'} />
            </nav>
          </Sider>
          <Drawer title="偏好与配置" placement="left" open={mobileMenuOpen} onClose={() => setMobileMenuOpen(false)}>
            <Menu selectedKeys={[currentPage]} items={configurationItems} onClick={selectPage} />
          </Drawer>
          <Content className="min-h-0 min-w-0 overflow-auto bg-k-canvas">{children}</Content>
        </Layout>
      </>}
    </Layout>
  </CommandBarContext.Provider>
}
