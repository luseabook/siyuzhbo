import { publicGet } from '../utils/request'

// Types
export interface ArticleCategory {
  id: string
  name: string
  sort_order: number
  article_count: number
}

export interface Article {
  id: string
  category_id: string
  category_name?: string
  title: string
  cover: string
  summary: string
  content: string
  author: string
  view_count: number
  published_at?: string
  created_at: string
}

export interface ArticleListResponse {
  total: number
  page: number
  per_page: number
  data: Article[]
}

export interface AgreementConfig {
  user_agreement: string
  privacy_policy: string
}

/**
 * Get article categories for help center
 * Backend: GET /api/v1/public/help/categories
 */
export function getHelpCategories(): Promise<ArticleCategory[]> {
  return publicGet('/help/categories')
}

/**
 * Get article list by category
 * Backend: GET /api/v1/public/help/articles
 */
export function getHelpArticles(params?: {
  category_id?: string
  keyword?: string
  page?: number
  per_page?: number
}): Promise<ArticleListResponse> {
  return publicGet('/help/articles', params)
}

/**
 * Get article detail
 * Backend: GET /api/v1/public/help/articles/:id
 */
export function getHelpArticleDetail(id: string): Promise<Article> {
  return publicGet(`/help/articles/${id}`)
}

/**
 * Get agreement config (user agreement and privacy policy)
 * Backend: GET /api/v1/public/agreement
 */
export function getAgreementConfig(): Promise<AgreementConfig> {
  return publicGet('/agreement')
}
