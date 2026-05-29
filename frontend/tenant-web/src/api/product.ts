import request from './request'

// API base path for operator product endpoints
const PRODUCT_BASE = '/operator/products'
const CATEGORY_BASE = '/operator/categories'
const BRAND_BASE = '/operator/brands'
const PRODUCT_LABEL_BASE = '/operator/product-labels'

// Types
export interface Product {
  id: string
  name: string
  description?: string
  main_image?: string
  images?: string[]
  video?: string
  price: number
  original_price?: number
  stock: number
  sales: number
  virtual_sales?: number
  status: 'draft' | 'online' | 'offline' | 'deleted'
  category_id?: string
  category_name?: string
  brand_id?: string
  brand_name?: string
  is_virtual: boolean
  virtual_fields?: string[]
  limit_buy: number
  min_buy: number
  sort: number
  is_hot: boolean
  is_new: boolean
  is_best: boolean
  is_recommend: boolean
  show_stock: boolean
  freight_type?: 'unified' | 'template'  // 运费类型
  unified_freight?: number               // 统一运费金额
  freight_tpl_id?: string                // 运费模板ID
  skus?: ProductSKU[]
  labels?: string[]
  created_at: string
  updated_at: string
}

export interface ProductSKU {
  id: string
  product_id: string
  sku_code?: string
  spec_values?: Record<string, string>
  price: number
  stock: number
  created_at: string
}

export interface CreateProductRequest {
  name: string
  description?: string
  main_image?: string
  images?: string[]
  video?: string
  price: number
  original_price?: number
  stock?: number
  category_id?: string
  brand_id?: string
  is_virtual?: boolean
  virtual_fields?: string[]
  limit_buy?: number
  min_buy?: number
  sort?: number
  is_hot?: boolean
  is_new?: boolean
  is_best?: boolean
  is_recommend?: boolean
  show_stock?: boolean
  freight_type?: 'unified' | 'template'
  unified_freight?: number
  freight_tpl_id?: string
  skus?: CreateProductSKUItem[]
  labels?: string[]
}

export interface CreateProductSKUItem {
  sku_code?: string
  spec_values?: Record<string, string>
  price: number
  stock?: number
}

export interface UpdateProductRequest {
  name?: string
  description?: string
  main_image?: string
  images?: string[]
  video?: string
  price?: number
  original_price?: number
  stock?: number
  category_id?: string
  brand_id?: string
  is_virtual?: boolean
  virtual_fields?: string[]
  limit_buy?: number
  min_buy?: number
  sort?: number
  is_hot?: boolean
  is_new?: boolean
  is_best?: boolean
  is_recommend?: boolean
  show_stock?: boolean
  freight_type?: 'unified' | 'template'
  unified_freight?: number
  freight_tpl_id?: string
  skus?: UpdateProductSKUItem[]
  labels?: string[]
}

export interface UpdateProductSKUItem {
  id?: string
  sku_code?: string
  spec_values?: Record<string, string>
  price: number
  stock?: number
}

export interface ProductFilter {
  name?: string
  category_id?: string
  brand_id?: string
  status?: string
  is_virtual?: boolean
  is_hot?: boolean
  is_new?: boolean
  is_best?: boolean
  min_price?: number
  max_price?: number
  page?: number
  per_page?: number
}

export interface ProductListResponse {
  total: number
  page: number
  per_page: number
  data: Product[]
}

// Commission policy types
export interface CommissionPolicy {
  product_id: string
  enabled: boolean
  first_rate: number
  second_rate: number
}

export interface UpdateCommissionPolicyRequest {
  enabled: boolean
  first_rate: number
  second_rate: number
}

export interface Category {
  id: string
  name: string
  icon?: string
  sort: number
  product_count?: number
}

export interface Brand {
  id: string
  name: string
  logo?: string
  sort: number
  product_count?: number
}

export interface ProductLabel {
  id: string
  name: string
  color?: string
  sort: number
  product_count?: number
}

// API functions

/**
 * Get product list with pagination and filters
 * GET /api/v1/operator/products
 */
export function getProductList(params: ProductFilter): Promise<ProductListResponse> {
  return request.get(PRODUCT_BASE, { params })
}

/**
 * Get product by ID
 * GET /api/v1/operator/products/:id
 */
export function getProduct(id: string): Promise<Product> {
  return request.get(`${PRODUCT_BASE}/${id}`)
}

/**
 * Create a new product
 * POST /api/v1/operator/products
 */
export function createProduct(data: CreateProductRequest): Promise<Product> {
  return request.post(PRODUCT_BASE, data)
}

/**
 * Update a product
 * PUT /api/v1/operator/products/:id
 */
export function updateProduct(id: string, data: UpdateProductRequest): Promise<Product> {
  return request.put(`${PRODUCT_BASE}/${id}`, data)
}

/**
 * Delete a product (soft delete)
 * DELETE /api/v1/operator/products/:id
 */
export function deleteProduct(id: string): Promise<void> {
  return request.delete(`${PRODUCT_BASE}/${id}`)
}

/**
 * Set product online
 * POST /api/v1/operator/products/:id/online
 */
export function setProductOnline(id: string): Promise<void> {
  return request.post(`${PRODUCT_BASE}/${id}/online`)
}

/**
 * Set product offline
 * POST /api/v1/operator/products/:id/offline
 */
export function setProductOffline(id: string): Promise<void> {
  return request.post(`${PRODUCT_BASE}/${id}/offline`)
}

/**
 * Update product status (online/offline)
 * Uses the appropriate endpoint based on status
 */
export async function updateProductStatus(id: string, status: string): Promise<void> {
  if (status === 'online') {
    await setProductOnline(id)
  } else if (status === 'offline') {
    await setProductOffline(id)
  } else {
    // For other statuses, use the batch endpoint with single product
    await batchUpdateProductStatus([id], status)
  }
}

/**
 * Batch update product status
 * POST /api/v1/operator/products/batch/status
 * Supports: online, offline, deleted
 */
export function batchUpdateProductStatus(productIds: string[], status: string): Promise<{ message: string; affected: number }> {
  return request.post(`${PRODUCT_BASE}/batch/status`, { product_ids: productIds, status })
}

/**
 * Batch set product labels
 * POST /api/v1/operator/products/batch/labels
 */
export function batchSetProductLabels(productIds: string[], labels: string[]): Promise<{ message: string; affected: number }> {
  return request.post(`${PRODUCT_BASE}/batch/labels`, { product_ids: productIds, labels })
}

/**
 * Batch update product category
 * Note: This uses the update endpoint for each product since there's no dedicated batch category endpoint
 */
export async function batchUpdateProductCategory(productIds: string[], categoryId: string): Promise<void> {
  // Update each product's category individually
  const promises = productIds.map(id => 
    updateProduct(id, { category_id: categoryId })
  )
  await Promise.all(promises)
}

/**
 * Batch delete products (soft delete)
 * Uses batch status update with 'deleted' status
 */
export function batchDeleteProducts(productIds: string[]): Promise<{ message: string; affected: number }> {
  return batchUpdateProductStatus(productIds, 'deleted')
}

// Category API

/**
 * Get category list with pagination
 * GET /api/v1/operator/categories
 */
export function getCategoryList(params?: { name?: string; page?: number; per_page?: number }): Promise<{ data: Category[]; total: number }> {
  return request.get(CATEGORY_BASE, { params })
}

/**
 * Get all categories (for dropdowns)
 * GET /api/v1/operator/categories/all
 */
export function getAllCategories(): Promise<Category[]> {
  return request.get(`${CATEGORY_BASE}/all`)
}

/**
 * Get category by ID
 * GET /api/v1/operator/categories/:id
 */
export function getCategory(id: string): Promise<Category> {
  return request.get(`${CATEGORY_BASE}/${id}`)
}

/**
 * Create a new category
 * POST /api/v1/operator/categories
 */
export function createCategory(data: { name: string; icon?: string; sort?: number }): Promise<Category> {
  return request.post(CATEGORY_BASE, data)
}

/**
 * Update a category
 * PUT /api/v1/operator/categories/:id
 */
export function updateCategory(id: string, data: { name?: string; icon?: string; sort?: number }): Promise<Category> {
  return request.put(`${CATEGORY_BASE}/${id}`, data)
}

/**
 * Delete a category
 * DELETE /api/v1/operator/categories/:id
 */
export function deleteCategory(id: string): Promise<void> {
  return request.delete(`${CATEGORY_BASE}/${id}`)
}

/**
 * Update category sort order
 * PUT /api/v1/operator/categories/sort
 */
export function updateCategorySort(categories: Array<{ id: string; sort: number }>): Promise<void> {
  return request.put(`${CATEGORY_BASE}/sort`, { categories })
}

// Brand API

/**
 * Get brand list with pagination
 * GET /api/v1/operator/brands
 */
export function getBrandList(params?: { name?: string; page?: number; per_page?: number }): Promise<{ data: Brand[]; total: number }> {
  return request.get(BRAND_BASE, { params })
}

/**
 * Get all brands (for dropdowns)
 * GET /api/v1/operator/brands/all
 */
export function getAllBrands(): Promise<Brand[]> {
  return request.get(`${BRAND_BASE}/all`)
}

// Product Label API

/**
 * Get product label list with pagination
 * GET /api/v1/operator/product-labels
 */
export function getProductLabelList(params?: { name?: string; page?: number; per_page?: number }): Promise<{ data: ProductLabel[]; total: number }> {
  return request.get(PRODUCT_LABEL_BASE, { params })
}

/**
 * Get all product labels (for dropdowns)
 * GET /api/v1/operator/product-labels/all
 */
export function getAllProductLabels(): Promise<ProductLabel[]> {
  return request.get(`${PRODUCT_LABEL_BASE}/all`)
}

// Upload API

/**
 * Upload image file
 * POST /api/v1/operator/upload/image
 */
export function uploadImage(file: File, category?: string): Promise<{ url: string }> {
  const formData = new FormData()
  formData.append('file', file)
  const url = category
    ? `/operator/upload/image?category=${encodeURIComponent(category)}`
    : '/operator/upload/image'

  return request.post<{ code: number; data: { url: string } }>(url, formData, {
    headers: { 'Content-Type': 'multipart/form-data' }
  }).then(res => res.data)
}

/**
 * Generate SKU combinations from specs
 * POST /api/v1/operator/products/generate-skus
 */
export function generateSKUs(specs: Array<{ name: string; values: string[] }>): Promise<Array<{ spec_values: Record<string, string> }>> {
  return request.post(`${PRODUCT_BASE}/generate-skus`, { specs })
}

/**
 * Copy a product
 * POST /api/v1/operator/products/:id/copy
 */
export function copyProduct(id: string): Promise<{ product: Product; message: string }> {
  return request.post(`${PRODUCT_BASE}/${id}/copy`)
}

/**
 * Get product commission policy
 * GET /api/v1/operator/products/:id/commission
 */
export function getProductCommission(id: string): Promise<CommissionPolicy> {
  return request.get(`${PRODUCT_BASE}/${id}/commission`).then(res => res.data)
}

/**
 * Update product commission policy
 * PUT /api/v1/operator/products/:id/commission
 */
export function updateProductCommission(id: string, data: UpdateCommissionPolicyRequest): Promise<CommissionPolicy> {
  return request.put(`${PRODUCT_BASE}/${id}/commission`, data).then(res => res.data)
}

/**
 * Get mini program QR code for a product
 * GET /api/v1/operator/products/:id/qrcode
 */
export function getProductMiniQRCode(productId: string): Promise<Blob> {
  return request.get(`${PRODUCT_BASE}/${productId}/qrcode`, {
    responseType: 'blob'
  })
}
