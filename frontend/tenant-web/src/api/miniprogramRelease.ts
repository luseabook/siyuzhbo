import request from './request'

export interface MiniProgramReleaseRecord {
  id: number
  version: string
  version_desc: string
  record_type: string
  status: string
  audit_status: string
  audit_id: string
  audit_reason: string
  operator_name: string
  source: string
  created_at: string
  completed_at: string | null
}

export interface MiniProgramReleaseListResult {
  code: number
  data: MiniProgramReleaseRecord[]
  total: number
  page: number
  per_page: number
}

export interface MiniProgramReleaseActionRequest {
  version?: string
  version_desc?: string
  operator_name?: string
  audit_id?: string
  audit_reason?: string
}

export interface MiniProgramReleaseActionResult {
  code: number
  message: string
  data: MiniProgramReleaseRecord
}

export interface MiniProgramReleaseListParams {
  page?: number
  per_page?: number
}

export interface MiniProgramAuditStatus {
  app_status: string
  audit_status: string
  audit_id: string
  audit_reason: string
  current_version: string
  current_version_desc: string
  can_upload: boolean
  can_submit_audit: boolean
  can_release: boolean
}

export interface MiniProgramAuditStatusResult {
  code: number
  data: MiniProgramAuditStatus
}

export function getMiniProgramVersionHistory(params: MiniProgramReleaseListParams) {
  return request.get<any, MiniProgramReleaseListResult>('/operator/miniprogram/version-history', { params })
}

export function getMiniProgramPublishRecords(params: MiniProgramReleaseListParams) {
  return request.get<any, MiniProgramReleaseListResult>('/operator/miniprogram/publish-records', { params })
}

export function getMiniProgramAuditStatus(auditID?: string) {
  const params = auditID ? { audit_id: auditID } : undefined
  return request.get<any, MiniProgramAuditStatusResult>('/operator/miniprogram/audit-status', { params })
}

export function uploadMiniProgramExperience(data: MiniProgramReleaseActionRequest) {
  return request.post<any, MiniProgramReleaseActionResult>('/operator/miniprogram/upload-experience', data)
}

export function submitMiniProgramAudit(data: MiniProgramReleaseActionRequest) {
  return request.post<any, MiniProgramReleaseActionResult>('/operator/miniprogram/submit-audit', data)
}

export function releaseMiniProgram(data: MiniProgramReleaseActionRequest) {
  return request.post<any, MiniProgramReleaseActionResult>('/operator/miniprogram/release', data)
}
