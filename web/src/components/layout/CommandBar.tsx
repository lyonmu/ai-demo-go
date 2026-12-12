import { useContext, type ReactNode } from 'react'
import { ArrowClockwiseIcon, CaretLeftIcon, ChatCircleDotsIcon, GearSixIcon, ListIcon, MoonIcon, SunIcon } from '@phosphor-icons/react'
import { KaguyaAvatar } from '../KaguyaAvatar'
import { GlassButtonGroup, GlassButtonGroupItem, GlassButtonGroupSeparator } from '../liquid-glass/glass-button-group'
import { CommandBarContext } from './commandBarContext'

export function CommandBar({ children, onRefresh, loading, refreshLabel = '刷新列表' }: {
  children?: ReactNode
  onRefresh?: () => void
  loading?: boolean
  refreshLabel?: string
}) {
  const navigation = useContext(CommandBarContext)
  const brand = <><KaguyaAvatar /><strong>Kaguya</strong></>
  const themeLabel = navigation?.isDark ? '切换到明亮模式' : '切换到暗黑模式'
  const collapseLabel = navigation?.collapsed ? '展开快捷操作' : '收起快捷操作'
  return <header className="command-bar">
    <div className="command-brand-slot">
      {children}
      {navigation
        ? <button type="button" className="command-brand" aria-label="Kaguya · 返回对话" onClick={navigation.onChat}>{brand}</button>
        : <div className="command-brand">{brand}</div>}
    </div>
    {(navigation || onRefresh) && <GlassButtonGroup aria-label="快捷操作" size="sm" material="clear" tint={0.9} tempo="quick" className="command-actions">
      {navigation && !navigation.collapsed && <>
        <GlassButtonGroupItem aria-label="对话管理" title="对话管理" aria-pressed={navigation.isChat} onClick={navigation.onChat}><ChatCircleDotsIcon aria-hidden /></GlassButtonGroupItem>
        <GlassButtonGroupItem aria-label="偏好与配置" title="偏好与配置" aria-pressed={!navigation.isChat} onClick={navigation.onSettings}><GearSixIcon aria-hidden /></GlassButtonGroupItem>
        <GlassButtonGroupSeparator />
        <GlassButtonGroupItem aria-label="切换颜色模式" title={themeLabel} onClick={navigation.onToggleColorMode}>
          {navigation.isDark ? <SunIcon aria-hidden /> : <MoonIcon aria-hidden />}
        </GlassButtonGroupItem>
      </>}
      {onRefresh && <GlassButtonGroupItem aria-label={refreshLabel} title={refreshLabel} disabled={loading} aria-busy={loading} onClick={onRefresh}>
        <ArrowClockwiseIcon aria-hidden className={loading ? 'motion-safe:animate-spin' : undefined} />
      </GlassButtonGroupItem>}
      {navigation && <GlassButtonGroupItem aria-label={collapseLabel} title={collapseLabel} aria-expanded={!navigation.collapsed} onClick={navigation.toggleCollapsed}>
        {navigation.collapsed ? <ListIcon aria-hidden /> : <CaretLeftIcon aria-hidden />}
      </GlassButtonGroupItem>}
    </GlassButtonGroup>}
  </header>
}
