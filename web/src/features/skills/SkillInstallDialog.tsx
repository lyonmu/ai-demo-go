import { useEffect, useRef, useState } from 'react'
import { Alert, App, Button, Form, Input, Modal, Select, Typography } from 'antd'
import { useProjects } from '../project/useProjects'
import { createSkill } from './api'
import { skillSourceLabels, skillSourceRoots } from './types'
import type { SkillCreate, SkillItem } from './types'
import { useSkills } from './useSkills'

interface Values {
  name: string
  description: string
  body: string
  sourceId: string
  target: 'user' | 'project'
  projectId: string
}

function ProjectDestination({ value, onChange }: { value?: string; onChange?: (value: string) => void }) {
  const { items, keyword, setKeyword, loading, loadingMore, hasMore, loadMore, error } = useProjects()

  return <>
    <Select value={value} onChange={onChange} placeholder="选择已登记的项目" aria-label="目标项目"
      showSearch={{ searchValue: keyword, onSearch: setKeyword, filterOption: false }}
      loading={loading || loadingMore} options={items.map(item => ({ value: item.id, label: item.name }))}
      onPopupScroll={event => {
        const el = event.currentTarget
        if (el.scrollHeight - el.scrollTop - el.clientHeight < 24) loadMore()
      }}
      popupRender={menu => <>{menu}{hasMore && <Button type="text" block onClick={loadMore} loading={loadingMore}>加载更多项目</Button>}</>}
    />
    {error && <Typography.Text type="danger">{error}</Typography.Text>}
  </>
}

function ImportSource({ projectId, value, onChange }: { projectId?: string; value?: string; onChange?: (value: string) => void }) {
  const { data, loading, error } = useSkills()
  const candidates = data?.items.filter(item => item.status !== 'invalid' && (item.source === 'shared' || projectId && item.source === 'user')) ?? []
  return <>
    <Select value={value} onChange={onChange} aria-label="导入来源" placeholder="选择要复制的 Skill" loading={loading}
      showSearch={{ optionFilterProp: 'label' }} options={candidates.map(item => ({ value: item.id, label: `${item.name} · ${skillSourceLabels[item.source]}` }))}
      notFoundContent={loading ? '加载中' : '没有可导入的 Skill'} />
    {error && <Typography.Text type="danger">{error}</Typography.Text>}
  </>
}

export function SkillInstallDialog({ projectId, action, onClose, onSaved }: {
  projectId?: string
  action: 'create' | 'import' | SkillItem
  onClose: () => void
  onSaved: () => void
}) {
  const { message } = App.useApp()
  const [form] = Form.useForm<Values>()
  const target = Form.useWatch('target', form)
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)
  const request = useRef<AbortController>(undefined)
  useEffect(() => () => request.current?.abort(), [])

  const save = async (values: Values) => {
    if (request.current) return
    const targetProject = projectId ?? (typeof action !== 'string' && values.target === 'project' ? values.projectId : undefined)
    const scope = { source: targetProject ? 'project' as const : 'user' as const, project_id: targetProject }
    const payload: SkillCreate = action === 'create'
      ? { ...scope, operation: 'create', name: values.name.trim(), description: values.description.trim(), body: values.body }
      : { ...scope, operation: 'copy', source_id: action === 'import' ? values.sourceId : action.id }
    const controller = new AbortController()
    request.current = controller
    setSaving(true)
    setError('')
    try {
      const item = await createSkill(payload, controller.signal)
      if (!controller.signal.aborted) {
        void message.success(item.status === 'active' ? 'Skill 已添加并启用' : 'Skill 已添加')
        onSaved()
        onClose()
      }
    } catch (err) {
      if (!controller.signal.aborted) setError(err instanceof Error ? err.message : 'Skill 保存失败')
    } finally {
      if (request.current === controller) request.current = undefined
      if (!controller.signal.aborted) setSaving(false)
    }
  }

  const title = action === 'create' ? '新建 Skill' : action === 'import' ? '导入 Skill' : `复制 ${action.name}`
  return <Modal open title={title} onCancel={saving ? undefined : onClose} onOk={() => form.submit()} confirmLoading={saving}
    okText={action === 'create' ? '保存' : '复制'} cancelText="取消" cancelButtonProps={{ disabled: saving }}>
    {error && <Alert type="error" title={error} showIcon className="mb-3" />}
    <Form form={form} layout="vertical" onFinish={save} initialValues={{ target: 'user' }} disabled={saving}>
      {typeof action === 'string' && <Typography.Paragraph type="secondary">目标目录 <Typography.Text code>{projectId ? '.skill/ 或已有 .Skill/' : skillSourceRoots.user}</Typography.Text></Typography.Paragraph>}
      {action === 'create' ? <>
        <Form.Item name="name" label="名称" rules={[{ required: true, pattern: /^[a-z0-9]+(-[a-z0-9]+)*$/, message: '请使用小写字母、数字和单连字符' }]}>
          <Input maxLength={64} placeholder="code-review" />
        </Form.Item>
        <Form.Item name="description" label="描述" rules={[{ required: true, whitespace: true, message: '请输入 Skill 描述' }]}>
          <Input.TextArea maxLength={1024} autoSize={{ minRows: 2, maxRows: 4 }} />
        </Form.Item>
        <Form.Item name="body" label="正文" rules={[{ required: true, whitespace: true, message: '请输入 Skill 正文' }]}>
          <Input.TextArea maxLength={65536} rows={8} placeholder="输入 Markdown 指令" />
        </Form.Item>
      </> : action === 'import' ? <Form.Item name="sourceId" label="导入来源" rules={[{ required: true, message: '请选择 Skill' }]}>
        <ImportSource projectId={projectId} />
      </Form.Item> : <>
        <Form.Item name="target" label="复制到" rules={[{ required: true }]}>
          <Select options={[{ value: 'user', label: skillSourceLabels.user }, { value: 'project', label: skillSourceLabels.project }]} />
        </Form.Item>
        {target === 'project' && <Form.Item name="projectId" label="目标项目" rules={[{ required: true, message: '请选择项目' }]}>
          <ProjectDestination />
        </Form.Item>}
      </>}
    </Form>
  </Modal>
}
