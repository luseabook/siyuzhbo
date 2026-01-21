import request from './request'

// Dashboard
export const dashboardApi = {
  getOverview: () => request.get('/dashboard/overview'),
  getOrderTrend: (params: { days?: number }) => request.get('/dashboard/order-trend', { params }),
  getSalesTrend: (params: { days?: number }) => request.get('/dashboard/sales-trend', { params }),
  getProductRanking: (params: { limit?: number }) => request.get('/dashboard/product-ranking', { params }),
}

// Product
export const productApi = {
  list: (params: any) => request.get('/products', { params }),
  getById: (id: string) => request.get(`/products/${id}`),
  create: (data: any) => request.post('/products', data),
  update: (id: string, data: any) => request.put(`/products/${id}`, data),
  delete: (id: string) => request.delete(`/products/${id}`),
  setOnline: (id: string) => request.post(`/products/${id}/online`),
  setOffline: (id: string) => request.post(`/products/${id}/offline`),
  updateStock: (id: string, data: any) => request.put(`/products/${id}/stock`, data),
  batchUpdateStatus: (data: any) => request.post('/products/batch/status', data),
}

// Category
export const categoryApi = {
  list: (params?: any) => request.get('/categories', { params }),
  listAll: () => request.get('/categories/all'),
  getById: (id: string) => request.get(`/categories/${id}`),
  create: (data: any) => request.post('/categories', data),
  update: (id: string, data: any) => request.put(`/categories/${id}`, data),
  delete: (id: string) => request.delete(`/categories/${id}`),
}

// Brand
export const brandApi = {
  list: (params?: any) => request.get('/brands', { params }),
  listAll: () => request.get('/brands/all'),
  getById: (id: string) => request.get(`/brands/${id}`),
  create: (data: any) => request.post('/brands', data),
  update: (id: string, data: any) => request.put(`/brands/${id}`, data),
  delete: (id: string) => request.delete(`/brands/${id}`),
}

// Product Label
export const productLabelApi = {
  list: (params?: any) => request.get('/product-labels', { params }),
  listAll: () => request.get('/product-labels/all'),
  create: (data: any) => request.post('/product-labels', data),
  update: (id: string, data: any) => request.put(`/product-labels/${id}`, data),
  delete: (id: string) => request.delete(`/product-labels/${id}`),
}

// Spec Template
export const specTemplateApi = {
  list: (params?: any) => request.get('/spec-templates', { params }),
  listAll: () => request.get('/spec-templates/all'),
  create: (data: any) => request.post('/spec-templates', data),
  update: (id: string, data: any) => request.put(`/spec-templates/${id}`, data),
  delete: (id: string) => request.delete(`/spec-templates/${id}`),
}

// Order
export const orderApi = {
  list: (params: any) => request.get('/orders', { params }),
  getById: (id: string) => request.get(`/orders/${id}`),
  getStatistics: () => request.get('/orders/statistics'),
  ship: (id: string, data: any) => request.post(`/orders/${id}/ship`, data),
  batchShip: (data: any) => request.post('/orders/batch/ship', data),
  cancel: (id: string, data?: any) => request.post(`/orders/${id}/cancel`, data),
  updateRemark: (id: string, data: any) => request.put(`/orders/${id}/remark`, data),
  export: (params: any) => request.post('/orders/export', params),
}

// Refund
export const refundApi = {
  list: (params: any) => request.get('/refunds', { params }),
  getById: (id: string) => request.get(`/refunds/${id}`),
  getStatistics: () => request.get('/refunds/statistics'),
  review: (id: string, data: any) => request.post(`/refunds/${id}/review`, data),
}

// After Sale
export const afterSaleApi = {
  list: (params: any) => request.get('/after-sales', { params }),
  getById: (id: string) => request.get(`/after-sales/${id}`),
  getStatistics: () => request.get('/after-sales/statistics'),
  process: (id: string, data: any) => request.post(`/after-sales/${id}/process`, data),
}

// Invoice
export const invoiceApi = {
  list: (params: any) => request.get('/invoices', { params }),
  getById: (id: string) => request.get(`/invoices/${id}`),
  issue: (id: string, data: any) => request.post(`/invoices/${id}/issue`, data),
}

// Live Room
export const liveRoomApi = {
  list: (params?: any) => request.get('/rooms', { params }),
  getById: (id: string) => request.get(`/rooms/${id}`),
  create: (data: any) => request.post('/rooms', data),
  update: (id: string, data: any) => request.put(`/rooms/${id}`, data),
  delete: (id: string) => request.delete(`/rooms/${id}`),
  startLive: (id: string) => request.post(`/rooms/${id}/start`),
  endLive: (id: string) => request.post(`/rooms/${id}/end`),
  getPushURL: (id: string) => request.get(`/rooms/${id}/push-url`),
  requestPushURL: (id: string) => request.post(`/rooms/${id}/push-url`),
}

// Room Product
export const roomProductApi = {
  list: (roomId: string) => request.get(`/rooms/${roomId}/products`),
  add: (roomId: string, data: any) => request.post(`/rooms/${roomId}/products`, data),
  remove: (roomId: string, productId: string) => request.delete(`/rooms/${roomId}/products/${productId}`),
  updateSort: (roomId: string, data: any) => request.put(`/rooms/${roomId}/products/sort`, data),
  setExplaining: (roomId: string, productId: string) => request.post(`/rooms/${roomId}/products/${productId}/explain`),
}

// Playback
export const playbackApi = {
  list: (params?: any) => request.get('/playbacks', { params }),
  getById: (id: string) => request.get(`/playbacks/${id}`),
  create: (data: any) => request.post('/playbacks', data),
  update: (id: string, data: any) => request.put(`/playbacks/${id}`, data),
  delete: (id: string) => request.delete(`/playbacks/${id}`),
}

// Robot
export const robotApi = {
  list: (params?: any) => request.get('/robots', { params }),
  getById: (id: string) => request.get(`/robots/${id}`),
  create: (data: any) => request.post('/robots', data),
  update: (id: string, data: any) => request.put(`/robots/${id}`, data),
  delete: (id: string) => request.delete(`/robots/${id}`),
  import: (data: any) => request.post('/robots/import', data),
}

// Member
export const memberApi = {
  list: (params: any) => request.get('/members', { params }),
  getById: (id: string) => request.get(`/members/${id}`),
  getStatistics: () => request.get('/members/statistics'),
  update: (id: string, data: any) => request.put(`/members/${id}`, data),
}

// User Tag
export const userTagApi = {
  list: (params?: any) => request.get('/user-tags', { params }),
  listAll: () => request.get('/user-tags/all'),
  create: (data: any) => request.post('/user-tags', data),
  update: (id: string, data: any) => request.put(`/user-tags/${id}`, data),
  delete: (id: string) => request.delete(`/user-tags/${id}`),
}

// User Group
export const userGroupApi = {
  list: (params?: any) => request.get('/user-groups', { params }),
  listAll: () => request.get('/user-groups/all'),
  create: (data: any) => request.post('/user-groups', data),
  update: (id: string, data: any) => request.put(`/user-groups/${id}`, data),
  delete: (id: string) => request.delete(`/user-groups/${id}`),
}

// Promoter
export const promoterApi = {
  list: (params: any) => request.get('/promoters', { params }),
  getById: (id: string) => request.get(`/promoters/${id}`),
  getStatistics: () => request.get('/promoters/statistics'),
  approve: (id: string) => request.post(`/promoters/${id}/approve`),
  reject: (id: string, data: any) => request.post(`/promoters/${id}/reject`, data),
}

// Promoter Level
export const promoterLevelApi = {
  list: (params?: any) => request.get('/promoter-levels', { params }),
  listAll: () => request.get('/promoter-levels/all'),
  create: (data: any) => request.post('/promoter-levels', data),
  update: (id: string, data: any) => request.put(`/promoter-levels/${id}`, data),
  delete: (id: string) => request.delete(`/promoter-levels/${id}`),
}

// Commission
export const commissionApi = {
  list: (params: any) => request.get('/commissions', { params }),
  getStatistics: () => request.get('/commissions/statistics'),
  settle: (id: string) => request.post(`/commissions/${id}/settle`),
  batchSettle: (data: any) => request.post('/commissions/batch/settle', data),
}

// Withdraw
export const withdrawApi = {
  list: (params: any) => request.get('/withdraws', { params }),
  getStatistics: () => request.get('/withdraws/statistics'),
  approve: (id: string) => request.post(`/withdraws/${id}/approve`),
  reject: (id: string, data: any) => request.post(`/withdraws/${id}/reject`, data),
  pay: (id: string, data?: any) => request.post(`/withdraws/${id}/pay`, data),
}

// Statistic
export const statisticApi = {
  getSales: (params: any) => request.get('/statistics/sales', { params }),
  getUser: (params: any) => request.get('/statistics/user', { params }),
  getLive: (params: any) => request.get('/statistics/live', { params }),
  getProduct: (params: any) => request.get('/statistics/product', { params }),
}

// Message
export const messageApi = {
  listSite: (params: any) => request.get('/messages/site', { params }),
  sendSite: (data: any) => request.post('/messages/site', data),
  listSubscribe: (params?: any) => request.get('/messages/subscribe', { params }),
  updateSubscribe: (id: string, data: any) => request.put(`/messages/subscribe/${id}`, data),
  getSmsConfig: () => request.get('/messages/sms/config'),
  updateSmsConfig: (data: any) => request.put('/messages/sms/config', data),
}

// Settings
export const settingsApi = {
  getShop: () => request.get('/settings/shop'),
  updateShop: (data: any) => request.put('/settings/shop', data),
  getPayment: () => request.get('/settings/payment'),
  updatePayment: (data: any) => request.put('/settings/payment', data),
}

// Freight
export const freightApi = {
  listTemplates: (params?: any) => request.get('/freight/templates', { params }),
  listAllTemplates: () => request.get('/freight/templates/all'),
  createTemplate: (data: any) => request.post('/freight/templates', data),
  updateTemplate: (id: string, data: any) => request.put(`/freight/templates/${id}`, data),
  deleteTemplate: (id: string) => request.delete(`/freight/templates/${id}`),
  listExpress: (params?: any) => request.get('/freight/express', { params }),
  listEnabledExpress: () => request.get('/freight/express/enabled'),
}

// Anchor
export const anchorApi = {
  list: (params?: any) => request.get('/anchors', { params }),
  getById: (id: string) => request.get(`/anchors/${id}`),
  create: (data: any) => request.post('/anchors', data),
  update: (id: string, data: any) => request.put(`/anchors/${id}`, data),
  delete: (id: string) => request.delete(`/anchors/${id}`),
}

// Upload
export const uploadApi = {
  uploadImage: (file: File) => {
    const formData = new FormData()
    formData.append('file', file)
    return request.post<{ code: number; data: { url: string } }>('/operator/upload/image', formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    }).then(res => res.data)
  },
  uploadVideo: (file: File) => {
    const formData = new FormData()
    formData.append('file', file)
    return request.post<{ code: number; data: { url: string } }>('/operator/upload/video', formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    }).then(res => res.data)
  },
}

// Live Screen
export const liveScreenApi = {
  getScreenInfo: (roomId: string) => request.get(`/screen/${roomId}`),
  getRealTimeData: (roomId: string) => request.get(`/screen/${roomId}/realtime`),
  getStatistics: (roomId: string) => request.get(`/screen/${roomId}/statistics`),
  sendMessage: (roomId: string, data: any) => request.post(`/screen/${roomId}/message`, data),
  listProducts: (roomId: string) => request.get(`/screen/${roomId}/products`),
  addProduct: (roomId: string, data: any) => request.post(`/screen/${roomId}/products`, data),
  removeProduct: (roomId: string, productId: string) => request.delete(`/screen/${roomId}/products/${productId}`),
}

// Complaint - 微信客诉管理
// 使用独立模块导出，详见 ./complaint.ts
export * from './complaint'
