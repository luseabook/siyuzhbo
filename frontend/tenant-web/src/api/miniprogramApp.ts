import request from './request'

export interface MiniProgramApp {
  id: string
  app_id: string
  app_secret?: string
  app_name: string
  original_id: string
  principal_name: string
  status: string
  current_version: string
  current_version_desc: string
  last_audit_status: string
  last_audit_reason: string
  last_audit_id: string
  last_uploaded_at: string | null
  last_released_at: string | null
  created_at?: string
  updated_at?: string
}

export interface UpdateMiniProgramAppRequest {
  id?: string
  app_id: string
  app_secret?: string
  app_name?: string
  original_id?: string
  principal_name?: string
  status?: string
  current_version?: string
  current_version_desc?: string
  last_audit_status?: string
  last_audit_reason?: string
  last_audit_id?: string
  last_uploaded_at?: string | null
  last_released_at?: string | null
}

export interface MiniProgramAppResponse {
  code: number
  data: MiniProgramApp
  message?: string
}

export interface MiniProgramAuditItem {
  address: string
  tag: string
  first_class: string
  second_class: string
  title: string
  remark?: string
}

export interface MiniProgramAuditItemsResponse {
  code: number
  data: MiniProgramAuditItem[]
  message?: string
}

export interface MiniProgramBuildConfig {
  'tenant-id': string
  'tenant-schema': string
  'app-id': string
  'api-base-url': string
  'api-public-url': string
  'static-url': string
  'ws-url': string
  'ws-base-url': string
  'backend-origin': string
  'output-dir': string
  mode: string
  'current-version'?: string
  'current-version-desc'?: string
  'app-name'?: string
  status?: string
}

export interface MiniProgramBuildConfigResponse {
  code: number
  data: MiniProgramBuildConfig
  message?: string
}

export const miniprogramAppApi = {
  getApp() {
    return request.get<any, MiniProgramAppResponse>('/operator/miniprogram/app')
  },

  updateApp(data: UpdateMiniProgramAppRequest) {
    return request.put<any, MiniProgramAppResponse>('/operator/miniprogram/app', data)
  },

  getAuditItems() {
    return request.get<any, MiniProgramAuditItemsResponse>('/operator/miniprogram/audit-items')
  },

  updateAuditItems(data: MiniProgramAuditItem[]) {
    return request.put<any, { code: number; message?: string }>('/operator/miniprogram/audit-items', data)
  },

  getBuildConfig() {
    return request.get<any, MiniProgramBuildConfigResponse>('/operator/miniprogram/build-config')
  },

  testConnection() {
    return request.post<any, { success: boolean; message?: string }>('/operator/miniprogram/test')
  }
}
