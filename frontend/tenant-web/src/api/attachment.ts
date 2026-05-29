import request from './request'

export interface AttachmentCategory {
  id: string
  name: string
  parent_id?: string
  sort?: number
  created_at?: string
}

export interface Attachment {
  id: string
  category_id: string
  name: string
  url: string
  file_type: 'image' | 'video' | 'file'
  file_size?: number
  mime_type?: string
  width?: number
  height?: number
  created_at?: string
}

export interface AttachmentListParams {
  category_id?: string
  file_type?: 'image' | 'video' | 'file'
  keyword?: string
  page?: number
  per_page?: number
}

export interface AttachmentListResponse {
  data: Attachment[]
  total: number
  page: number
  per_page: number
}

export interface CreateAttachmentRequest {
  category_id?: string
  name: string
  url: string
  file_size?: number
  mime_type?: string
  width?: number
  height?: number
}

export function getAttachmentCategories(): Promise<AttachmentCategory[]> {
  return request.get('/operator/attachment-categories')
}

export function getAttachments(params: AttachmentListParams): Promise<AttachmentListResponse> {
  return request.get('/operator/attachments', { params })
}

export function createAttachment(data: CreateAttachmentRequest): Promise<Attachment> {
  return request.post('/operator/attachments', data)
}

export function deleteAttachment(id: string): Promise<void> {
  return request.delete(`/operator/attachments/${id}`)
}
