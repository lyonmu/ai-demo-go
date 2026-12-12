import { ReloadOutlined, SearchOutlined } from '@ant-design/icons'
import { ArrowClockwiseIcon } from '@phosphor-icons/react'
import { Button, Input, Space } from 'antd'
import { GlassPrimaryButton } from '../../components/GlassPrimaryButton'

type CatalogToolbarProps = {
  title: string
  description: string
  placeholder: string
  keyword: string
  loading: boolean
  syncing: boolean
  onChange: (keyword: string) => void
  onSearch: () => void
  onReload: () => void
  onSync: () => void
}

export function CatalogToolbar({ title, description, placeholder, keyword, loading, syncing, onChange, onSearch, onReload, onSync }: CatalogToolbarProps) {
  return <>
    <div className="ai-panel-heading">
      <h2 className="lunar-page-title">{title}</h2>
      <Space wrap>
        <Button icon={<ReloadOutlined />} loading={loading} onClick={onReload}>重新加载</Button>
        <GlassPrimaryButton icon={<ArrowClockwiseIcon aria-hidden />} loading={syncing} onClick={onSync}>立即同步</GlassPrimaryButton>
      </Space>
    </div>
    <Input.Search aria-label={`检索${title}`} allowClear className="max-w-[520px]" enterButton={<SearchOutlined />}
      placeholder={placeholder} value={keyword} onChange={event => onChange(event.target.value)} onSearch={onSearch} />
    <p className="mt-2 mb-3 text-sm text-k-text-muted">{description}</p>
  </>
}
