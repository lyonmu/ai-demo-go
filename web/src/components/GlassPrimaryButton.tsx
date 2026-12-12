import type { ComponentProps } from 'react'
import { CircleNotchIcon } from '@phosphor-icons/react'
import { GlassButton } from './liquid-glass/glass-button'

type Props = Omit<ComponentProps<typeof GlassButton>, 'material'> & { loading?: boolean }

export function GlassPrimaryButton({ loading, disabled, icon, className = '', ...props }: Props) {
  return <GlassButton {...props} material="tinted" iconPosition="start" disabled={disabled || loading}
    aria-busy={loading} icon={loading ? <CircleNotchIcon aria-hidden className="motion-safe:animate-spin" /> : icon}
    className={`k-glass-primary bg-k-glass-action ${className}`} />
}
