import { createContext } from 'react'

export const CommandBarContext = createContext<{
  isDark: boolean
  isChat: boolean
  collapsed: boolean
  toggleCollapsed: () => void
  onChat: () => void
  onSettings: () => void
  onToggleColorMode: () => void
} | undefined>(undefined)
