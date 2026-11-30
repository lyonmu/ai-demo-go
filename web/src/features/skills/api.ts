import { get, post, guardFailure, guardSuccess, isArrayOf, isBoolean, isOptional, isRecord, isString } from '../../api/http'
import { requestJson } from '../../api/transport'
import type { SkillCandidate, SkillCreate, SkillDetail, SkillDiagnostic, SkillItem, SkillList, SkillSource } from './types'

const path = '/v1/skills'
const itemPath = (id: string) => `${path}/${encodeURIComponent(id)}`
export const isSkillSource = (v: unknown): v is SkillSource => v === 'project' || v === 'user' || v === 'shared'

function isCandidate(value: unknown): value is SkillCandidate {
  return isRecord(value) && isString(value.id) && isString(value.name) && isString(value.description) &&
    isSkillSource(value.source) && isString(value.relative_dir)
}

function isDiagnostic(value: unknown): value is SkillDiagnostic {
  return isRecord(value) && isSkillSource(value.source) && isString(value.root) && isString(value.code) && isString(value.message)
}

function isItem(value: unknown): value is SkillItem {
  return isRecord(value) && isBoolean(value.enabled) && isBoolean(value.can_delete) &&
    (value.status === 'active' || value.status === 'disabled' || value.status === 'shadowed' || value.status === 'invalid') &&
    isOptional(value.project_id, isString) && isOptional(value.diagnostic, isDiagnostic) &&
    isOptional(value.shadowed_by, isCandidate) && isOptional(value.fallback, isCandidate) && isCandidate(value)
}

function listGuard<T>(isEntry: (value: unknown) => value is T) {
  return (value: unknown) => isRecord(value) && isArrayOf(value.items, isEntry) && isArrayOf(value.diagnostics, isDiagnostic)
    ? guardSuccess({ items: value.items, diagnostics: value.diagnostics }) : guardFailure('Skill 列表格式不正确')
}

const itemGuard = (value: unknown) => isItem(value) ? guardSuccess(value) : guardFailure('Skill 信息格式不正确')
const detailGuard = (value: unknown) => {
  if (!isRecord(value) || !isString(value.revision) || !isOptional(value.document, isString)) return guardFailure('Skill 详情格式不正确')
  const { revision, document } = value
  return isItem(value) ? guardSuccess({ ...value, revision, document }) : guardFailure('Skill 详情格式不正确')
}

export const fetchSkills = (projectId?: string, signal?: AbortSignal) => get<SkillList>(path, { project_id: projectId }, signal, listGuard(isItem))
export const fetchEffectiveSkills = (scope: { projectId?: string; conversationId?: string }, signal?: AbortSignal) =>
  get<SkillList<SkillCandidate>>(`${path}/effective`, { project_id: scope.projectId, conversation_id: scope.conversationId }, signal, listGuard(isCandidate))
export const fetchSkill = (id: string, projectId?: string, signal?: AbortSignal) =>
  get<SkillDetail>(itemPath(id), { project_id: projectId }, signal, detailGuard)
export const createSkill = (payload: SkillCreate, signal?: AbortSignal) => post<SkillItem>(path, payload, signal, itemGuard)
export const setSkillEnabled = (id: string, enabled: boolean, projectId?: string, signal?: AbortSignal) =>
  requestJson<SkillItem>('PUT', `${itemPath(id)}/state`, { query: { project_id: projectId }, body: { enabled }, signal }, itemGuard)
export const deleteSkill = (id: string, revision: string, projectId?: string, signal?: AbortSignal) =>
  requestJson<{ removed: boolean; cleanup_failed?: boolean }>('DELETE', itemPath(id), { query: { project_id: projectId }, headers: { 'If-Match': `"${revision}"` }, signal }, value =>
    isRecord(value) && isBoolean(value.removed) && isOptional(value.cleanup_failed, isBoolean)
      ? guardSuccess({ removed: value.removed, cleanup_failed: value.cleanup_failed }) : guardFailure('Skill 删除结果格式不正确'))
