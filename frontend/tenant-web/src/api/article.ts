import request from './request'

// API base paths
const ARTICLE_PATH = '/operator/articles'
const CATEGORY_PATH = '/operator/article-categories'

// Types
export type ArticleStatus = 'draft' | 'published' | 'offline'

export interface ArticleCategory {
  id: string
  tenant_id: string
  name: string
  sort_order: number
  status: string
  article_count: number
  created_at: string
  updated_at: string
}

export interface Article {
  id: string
  tenant_id: string
  category_id: string
  category_name?: string
  title: string
  cover: string
  summary: string
  content: string
  author: string
  sort_order: number
  view_count: number
  status: ArticleStatus
  published_at?: string
  created_at: string
  updated_at: string
}

export interface CreateArticleCategoryRequest {
  name: string
  sort_order?: number
  status?: string
}

export interface UpdateArticleCategoryRequest {
  name?: string
  sort_order?: number
  status?: string
}

export interface ArticleCategoryFilter {
  keyword?: string
  status?: string
  page?: number
  per_page?: number
}

export interface ArticleCategoryListResponse {
  total: number
  page: number
  per_page: number
  data: ArticleCategory[]
}

export interface CreateArticleRequest {
  category_id: string
  title: string
  cover?: string
  summary?: string
  content: string
  author?: string
  sort_order?: number
  status?: ArticleStatus
}

export interface UpdateArticleRequest {
  category_id?: string
  title?: string
  cover?: string
  summary?: string
  content?: string
  author?: string
  sort_order?: number
}

export interface ArticleFilter {
  category_id?: string
  keyword?: string
  status?: ArticleStatus
  start_date?: string
  end_date?: string
  page?: number
  per_page?: number
}

export interface ArticleListResponse {
  total: number
  page: number
  per_page: number
  data: Article[]
}

export interface ArticleStatistics {
  total_articles: number
  published_articles: number
  draft_articles: number
  offline_articles: number
  total_categories: number
  total_view_count: number
}

// ==================== Category API ====================

/**
 * Get article category list
 */
export function getArticleCategoryList(params: ArticleCategoryFilter): Promise<ArticleCategoryListResponse> {
  return request.get(CATEGORY_PATH, { params })
}

/**
 * Get all article categories (for dropdowns)
 */
export function getAllArticleCategories(): Promise<ArticleCategory[]> {
  return request.get(`${CATEGORY_PATH}/all`)
}

/**
 * Get article category by ID
 */
export function getArticleCategory(id: string): Promise<ArticleCategory> {
  return request.get(`${CATEGORY_PATH}/${id}`)
}

/**
 * Create article category
 */
export function createArticleCategory(data: CreateArticleCategoryRequest): Promise<ArticleCategory> {
  return request.post(CATEGORY_PATH, data)
}

/**
 * Update article category
 */
export function updateArticleCategory(id: string, data: UpdateArticleCategoryRequest): Promise<ArticleCategory> {
  return request.put(`${CATEGORY_PATH}/${id}`, data)
}

/**
 * Delete article category
 */
export function deleteArticleCategory(id: string): Promise<void> {
  return request.delete(`${CATEGORY_PATH}/${id}`)
}

// ==================== Article API ====================

/**
 * Get article list
 */
export function getArticleList(params: ArticleFilter): Promise<ArticleListResponse> {
  return request.get(ARTICLE_PATH, { params })
}

/**
 * Get article by ID
 */
export function getArticle(id: string): Promise<Article> {
  return request.get(`${ARTICLE_PATH}/${id}`)
}

/**
 * Create article
 */
export function createArticle(data: CreateArticleRequest): Promise<Article> {
  return request.post(ARTICLE_PATH, data)
}

/**
 * Update article
 */
export function updateArticle(id: string, data: UpdateArticleRequest): Promise<Article> {
  return request.put(`${ARTICLE_PATH}/${id}`, data)
}

/**
 * Delete article
 */
export function deleteArticle(id: string): Promise<void> {
  return request.delete(`${ARTICLE_PATH}/${id}`)
}

/**
 * Update article status
 */
export function updateArticleStatus(id: string, status: ArticleStatus): Promise<Article> {
  return request.put(`${ARTICLE_PATH}/${id}/status`, { status })
}

/**
 * Get article statistics
 */
export function getArticleStatistics(): Promise<ArticleStatistics> {
  return request.get(`${ARTICLE_PATH}/statistics`)
}

// Display helpers
export const ARTICLE_STATUS_MAP: Record<ArticleStatus, { label: string; type: string }> = {
  draft: { label: '草稿', type: 'info' },
  published: { label: '已发布', type: 'success' },
  offline: { label: '已下架', type: 'warning' }
}

export const CATEGORY_STATUS_MAP: Record<string, { label: string; type: string }> = {
  enabled: { label: '启用', type: 'success' },
  disabled: { label: '禁用', type: 'info' }
}

export function getStatusLabel(status: ArticleStatus): string {
  return ARTICLE_STATUS_MAP[status]?.label || status
}

export function getStatusType(status: ArticleStatus): string {
  return ARTICLE_STATUS_MAP[status]?.type || 'info'
}

export function getCategoryStatusLabel(status: string): string {
  return CATEGORY_STATUS_MAP[status]?.label || status
}

export function getCategoryStatusType(status: string): string {
  return CATEGORY_STATUS_MAP[status]?.type || 'info'
}
