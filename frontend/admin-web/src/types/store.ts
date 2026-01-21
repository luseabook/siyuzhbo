/**
 * 平台管理端 - Store状态类型定义
 */

// ============ 用户Store ============

/**
 * 管理员用户信息
 */
export interface AdminUserInfo {
  id: string
  username: string
  nickname?: string
  avatar?: string
  role: string
  role_name?: string
  permissions: string[]
}

/**
 * 用户Store状态
 */
export interface UserStoreState {
  token: string
  userInfo: AdminUserInfo | null
  isLoggedIn: boolean
}

/**
 * 用户Store Actions
 */
export interface UserStoreActions {
  setToken: (token: string) => void
  setUserInfo: (info: AdminUserInfo) => void
  logout: () => void
  initToken: () => void
  hasPermission: (permission: string) => boolean
}

// ============ 应用Store ============

/**
 * 应用Store状态
 */
export interface AppStoreState {
  sidebarCollapsed: boolean
  loading: boolean
  theme: 'light' | 'dark'
}

/**
 * 应用Store Actions
 */
export interface AppStoreActions {
  toggleSidebar: () => void
  setLoading: (value: boolean) => void
  setTheme: (theme: 'light' | 'dark') => void
}

// ============ 租户Store ============

/**
 * 租户筛选条件
 */
export interface TenantFilter {
  status?: string
  name?: string
  page?: number
  per_page?: number
}

/**
 * 租户Store状态
 */
export interface TenantStoreState {
  tenantList: TenantListItem[]
  currentTenant: TenantDetail | null
  filter: TenantFilter
  total: number
  isLoading: boolean
}

/**
 * 租户列表项
 */
export interface TenantListItem {
  id: string
  name: string
  contact_name: string
  contact_phone: string
  status: string
  created_at: string
}

/**
 * 租户详情
 */
export interface TenantDetail {
  id: string
  name: string
  contact_name: string
  contact_phone: string
  email: string
  logo?: string
  status: string
  config?: TenantConfigInfo
  quota_usage?: QuotaUsageInfo
  statistics?: TenantStatisticsInfo
  created_at: string
  updated_at: string
}

/**
 * 租户配置信息
 */
export interface TenantConfigInfo {
  traffic_quota: number
  used_traffic: number
  prepaid_balance: number
  max_rooms: number
  max_products: number
  max_members: number
}

/**
 * 配额使用信息
 */
export interface QuotaUsageInfo {
  traffic_percent: number
  rooms_percent: number
  products_percent: number
  members_percent: number
}

/**
 * 租户统计信息
 */
export interface TenantStatisticsInfo {
  total_orders: number
  total_sales: number
  total_members: number
  active_live_rooms: number
}

// ============ 流量Store ============

/**
 * 流量Store状态
 */
export interface TrafficStoreState {
  packages: TrafficPackageItem[]
  purchases: TrafficPurchaseItem[]
  allocations: TrafficAllocationItem[]
  statistics: TrafficStatisticsInfo | null
  isLoading: boolean
}

/**
 * 流量包项
 */
export interface TrafficPackageItem {
  id: string
  name: string
  traffic_amount: number
  price: number
  validity_days: number
  status: string
}

/**
 * 流量采购项
 */
export interface TrafficPurchaseItem {
  id: string
  package_name: string
  traffic_amount: number
  price: number
  payment_status: string
  created_at: string
}

/**
 * 流量分配项
 */
export interface TrafficAllocationItem {
  id: string
  tenant_name: string
  traffic_amount: number
  allocated_by: string
  created_at: string
}

/**
 * 流量统计信息
 */
export interface TrafficStatisticsInfo {
  total_purchased: number
  total_allocated: number
  total_used: number
  available: number
}

// ============ 密钥Store ============

/**
 * 密钥Store状态
 */
export interface KeyStoreState {
  keyConfigs: KeyConfigItem[]
  currentConfig: KeyConfigDetail | null
  isLoading: boolean
}

/**
 * 密钥配置项
 */
export interface KeyConfigItem {
  id: string
  type: string
  name: string
  is_active: boolean
  updated_at: string
}

/**
 * 密钥配置详情
 */
export interface KeyConfigDetail {
  id: string
  type: string
  name: string
  config: Record<string, string>
  is_active: boolean
}

// ============ 统计Store ============

/**
 * 平台统计Store状态
 */
export interface StatisticsStoreState {
  overview: PlatformOverviewInfo | null
  tenantRanks: TenantRankItem[]
  trends: PlatformTrendItem[]
  isLoading: boolean
  lastUpdated: string | null
}

/**
 * 平台概览信息
 */
export interface PlatformOverviewInfo {
  total_tenants: number
  active_tenants: number
  pending_tenants: number
  total_traffic_used: number
  total_revenue: number
  today_revenue: number
}

/**
 * 租户排行项
 */
export interface TenantRankItem {
  tenant_id: string
  tenant_name: string
  value: number
  rank: number
}

/**
 * 平台趋势项
 */
export interface PlatformTrendItem {
  date: string
  new_tenants: number
  active_tenants: number
  traffic_used: number
  revenue: number
}
