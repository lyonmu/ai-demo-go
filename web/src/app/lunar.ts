// Lunar UI 的颜色单一来源：Ant Design、CSS 与图表共用，不改变用户的主题偏好。
export const lunarPalettes = {
  light: {
    canvas: '#f6f7fb', panel: '#eff2f8', rail: '#eff2f8',
    surface: '#ffffff', elevated: '#ffffff', hover: '#eff2f8', selected: '#e0e8f8',
    border: '#dee3ee', borderSoft: '#e4e8f1', borderStrong: '#cbd3e3',
    text: '#252a39', textMuted: '#566079', textSubtle: '#59657c',
    primary: '#3c518d', onPrimary: '#ffffff', context: '#176f80', contextSoft: '#eaf5f7',
    success: '#247547', successSoft: '#e9f2ec', warning: '#875811', warningSoft: '#faf4e9',
    danger: '#b62e44', dangerSoft: '#f7ebed',
    commandBase: '#f8faff', commandColor: '#dce8fc', commandTint: '#f1f5ff',
    glassAction: '#3c518d', glassModel: '#e9eef9', composerWash: '#edf1fa',
    shadow: '0 4px 16px rgb(11 14 20 / 4%)', shadowElevated: '0 12px 36px rgb(11 14 20 / 12%)',
  },
  dark: {
    canvas: '#181b23', panel: '#1a1e28', rail: '#181b23',
    surface: '#1c202b', elevated: '#222836', hover: '#293349', selected: '#2d3b58',
    border: '#30394c', borderSoft: '#2c3445', borderStrong: '#434d64',
    text: '#edf0f9', textMuted: '#b1bcd5', textSubtle: '#a6b1cb',
    primary: '#b6c9f2', onPrimary: '#192339', context: '#68d5e8', contextSoft: '#142830',
    success: '#63c995', successSoft: '#1c3026', warning: '#e8b86a', warningSoft: '#2a241b',
    danger: '#ff6b7a', dangerSoft: '#35212a',
    commandBase: '#202638', commandColor: '#2c3d63', commandTint: '#253149',
    glassAction: '#455d99', glassModel: '#2a364e', composerWash: '#20283b',
    shadow: '0 4px 16px rgb(0 0 0 / 8%)', shadowElevated: '0 12px 36px rgb(0 0 0 / 24%)',
  },
} as const

export const lunarTypography = {
  ui: '-apple-system, BlinkMacSystemFont, "SF Pro Text", "PingFang SC", "Segoe UI", sans-serif',
  mono: '"SFMono-Regular", "SF Mono", Menlo, Monaco, Consolas, monospace',
}

export const lunarChartColors = {
  light: { activity: ['#c6e8ed', '#8dcbd6', '#499bac', '#176f80'], reasoning: '#887899', cached: '#778696' },
  dark: { activity: ['#234650', '#326d7a', '#479dae', '#68d5e8'], reasoning: '#b7a1d5', cached: '#8399b0' },
}

export function applyLunarPalette(mode: keyof typeof lunarPalettes, root: HTMLElement) {
  for (const [name, value] of Object.entries(lunarPalettes[mode])) {
    root.style.setProperty(`--k-${name.replace(/[A-Z]/g, letter => `-${letter.toLowerCase()}`)}`, value)
  }
}
