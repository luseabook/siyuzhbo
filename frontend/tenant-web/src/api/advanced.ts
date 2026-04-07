import request from './request'

const BASE = '/operator'

// ============================================================
// 砍价活动
// ============================================================
export const bargainApi = {
  list: (params: Record<string, any>) => request.get(`${BASE}/bargain/list`, { params }),
  create: (data: Record<string, any>) => request.post(`${BASE}/bargain`, data),
  update: (id: string, data: Record<string, any>) => request.put(`${BASE}/bargain/${id}`, data),
  delete: (id: string) => request.delete(`${BASE}/bargain/${id}`)
}

// ============================================================
// 预售活动
// ============================================================
export const presaleApi = {
  list: (params: Record<string, any>) => request.get(`${BASE}/presale/list`, { params }),
  create: (data: Record<string, any>) => request.post(`${BASE}/presale`, data),
  update: (id: string, data: Record<string, any>) => request.put(`${BASE}/presale/${id}`, data),
  delete: (id: string) => request.delete(`${BASE}/presale/${id}`)
}

// ============================================================
// 抽奖活动
// ============================================================
export const lotteryApi = {
  list: (params: Record<string, any>) => request.get(`${BASE}/lottery/list`, { params }),
  create: (data: Record<string, any>) => request.post(`${BASE}/lottery`, data),
  update: (id: string, data: Record<string, any>) => request.put(`${BASE}/lottery/${id}`, data),
  delete: (id: string) => request.delete(`${BASE}/lottery/${id}`)
}

// ============================================================
// 电子面单
// ============================================================
export const waybillApi = {
  list: () => request.get(`${BASE}/waybill/list`),
  save: (data: Record<string, any>) => request.post(`${BASE}/waybill`, data),
  delete: (id: string) => request.delete(`${BASE}/waybill/${id}`)
}

// ============================================================
// 万能表单
// ============================================================
export const formApi = {
  listTemplates: (params: Record<string, any>) => request.get(`${BASE}/form/templates`, { params }),
  createTemplate: (data: Record<string, any>) => request.post(`${BASE}/form/templates`, data),
  updateTemplate: (id: string, data: Record<string, any>) => request.put(`${BASE}/form/templates/${id}`, data),
  deleteTemplate: (id: string) => request.delete(`${BASE}/form/templates/${id}`),
  listSubmissions: (id: string, params: Record<string, any>) => request.get(`${BASE}/form/templates/${id}/submissions`, { params })
}
