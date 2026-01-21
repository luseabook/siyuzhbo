/**
 * 平台管理端 - 数据模型类型定义
 */

// ============ 管理员相关 ============

/**
 * 管理员状态
 */
export type AdminStatus = 'active' | 'disabled'

/**
 * 管理员
 */
export interface Admin {
  id: string
  username: string
  nickname?: string
  avatar?: string
  email?: string
  phone?: string
  role_id: string
  role_name?: string
  status: AdminStatus
  last_login_at?: string
  last_login_ip?: string
  created_at: string
  updated_at: string
}

/**
 * 角色
 */
export interface Role {
  id: string
  name: string
  description?: string
  permissions: string[]
  admin_count?: number
  is_system?: boolean
  created_at: string
  updated_at: string
}

/**
 * 权限
 */
export interface Permission {
  id: string
  name: string
  code: string
  type: 'menu' | 'button' | 'api'
  parent_id?: string
  path?: string
  icon?: string
  sort: number
  children?: Permission[]
}

// ============ 租户相关 ============

/**
 * 租户状态
 */
export type TenantStatus = 'pending' | 'active' | 'disabled'

/**
 * 租户
 */
export interface Tenant {
  id: string
  name: string
  contact_name: string
  contact_phone: string
  email: string
  logo?: string
  status: TenantStatus
  created_at: string
  updated_at: string
}

/**
 * 租户配置
 */
export interface TenantConfig {
  tenant_id: string
  traffic_quota: number
  used_traffic: number
  prepaid_balance: number
  max_rooms: number
  max_products: number
  max_members: number
  updated_at: string
}

/**
 * 租户配额
 */
export interface TenantQuota {
  tenant_id: string
  traffic_quota: number
  max_rooms: number
  max_products: number
  max_members: number
  max_concurrent_live: number
  max_storage: number
  max_bandwidth: number
}

/**
 * 配额使用情况
 */
export interface QuotaUsage {
  tenant_id: string
  traffic_used: number
  traffic_quota: number
  traffic_percent: number
  rooms_used: number
  rooms_quota: number
  rooms_percent: number
  products_used: number
  products_quota: number
  products_percent: number
  members_used: number
  members_quota: number
  members_percent: number
  concurrent_live: number
  concurrent_quota: number
  concurrent_percent: number
  storage_used: number
  storage_quota: number
  storage_percent: number
}

/**
 * 租户统计
 */
export interface TenantStatistics {
  total_orders: number
  total_sales: number
  today_orders: number
  today_sales: number
  total_live_rooms: number
  active_live_rooms: number
  total_products: number
  online_products: number
  total_members: number
  active_members: number
  total_playbacks: number
}

/**
 * 租户活动
 */
export interface TenantActivity {
  last_login_at?: string
  last_order_at?: string
  last_live_at?: string
  heartbeat_status: 'online' | 'offline' | 'degraded'
  last_heartbeat_at?: string
}

/**
 * 租户监控数据
 */
export interface TenantMonitorData {
  tenant_id: string
  tenant_name: string
  status: TenantStatus
  quota_usage?: QuotaUsage
  statistics?: TenantStatistics
  recent_activity?: TenantActivity
}

// ============ 流量管理相关 ============

/**
 * 流量包状态
 */
export type TrafficPackageStatus = 'active' | 'expired' | 'depleted'

/**
 * 流量包
 */
export interface TrafficPackage {
  id: string
  name: string
  traffic_amount: number
  price: number
  validity_days: number
  status: TrafficPackageStatus
  created_at: string
}

/**
 * 流量采购记录
 */
export interface TrafficPurchase {
  id: string
  package_id: string
  package_name: string
  traffic_amount: number
  price: number
  payment_method: string
  payment_status: 'pending' | 'paid' | 'failed'
  expire_at: string
  created_at: string
}

/**
 * 流量分配记录
 */
export interface TrafficAllocation {
  id: string
  tenant_id: string
  tenant_name: string
  traffic_amount: number
  allocated_by: string
  remark?: string
  created_at: string
}

/**
 * 流量使用记录
 */
export interface TrafficUsage {
  id: string
  tenant_id: string
  tenant_name: string
  room_id?: string
  room_name?: string
  traffic_used: number
  usage_type: 'live' | 'playback' | 'upload'
  created_at: string
}

/**
 * 流量统计
 */
export interface TrafficStatistics {
  total_purchased: number
  total_allocated: number
  total_used: number
  available: number
  today_used: number
  this_month_used: number
}

/**
 * 流量预警配置
 */
export interface TrafficAlertConfig {
  enabled: boolean
  threshold_percent: number
  alert_emails: string[]
  alert_phones: string[]
}

// ============ 密钥配置相关 ============

/**
 * 密钥类型
 */
export type KeyType = 'aliyun_live' | 'aliyun_oss' | 'aliyun_sms' | 'wechat_pay' | 'alipay' | 'kuaidi100'

/**
 * 密钥配置
 */
export interface KeyConfig {
  id: string
  type: KeyType
  name: string
  config: Record<string, string>
  is_active: boolean
  created_at: string
  updated_at: string
}

/**
 * 阿里云直播配置
 */
export interface AliyunLiveConfig {
  access_key_id: string
  access_key_secret: string
  push_domain: string
  pull_domain: string
  app_name: string
  auth_key: string
  auth_expire: number
}

/**
 * 阿里云OSS配置
 */
export interface AliyunOSSConfig {
  access_key_id: string
  access_key_secret: string
  bucket: string
  endpoint: string
  region: string
  cdn_domain?: string
}

/**
 * 阿里云短信配置
 */
export interface AliyunSMSConfig {
  access_key_id: string
  access_key_secret: string
  sign_name: string
  template_codes: Record<string, string>
}

/**
 * 微信支付配置
 */
export interface WechatPayConfig {
  app_id: string
  mch_id: string
  api_key: string
  cert_path: string
  key_path: string
  notify_url: string
}

/**
 * 支付宝配置
 */
export interface AlipayConfig {
  app_id: string
  private_key: string
  public_key: string
  notify_url: string
  return_url: string
}

/**
 * 快递100配置
 */
export interface Kuaidi100Config {
  key: string
  customer: string
  secret: string
}

// ============ 系统日志相关 ============

/**
 * 操作日志
 */
export interface OperationLog {
  id: string
  admin_id: string
  admin_name: string
  module: string
  action: string
  target_type?: string
  target_id?: string
  content: string
  ip: string
  user_agent?: string
  created_at: string
}

/**
 * 登录日志
 */
export interface LoginLog {
  id: string
  admin_id: string
  admin_name: string
  login_type: 'login' | 'logout'
  ip: string
  location?: string
  device?: string
  browser?: string
  status: 'success' | 'failed'
  fail_reason?: string
  created_at: string
}

// ============ 平台统计相关 ============

/**
 * 平台概览统计
 */
export interface PlatformOverview {
  total_tenants: number
  active_tenants: number
  pending_tenants: number
  disabled_tenants: number
  total_traffic_purchased: number
  total_traffic_used: number
  total_revenue: number
  today_revenue: number
  this_month_revenue: number
}

/**
 * 租户排行
 */
export interface TenantRank {
  tenant_id: string
  tenant_name: string
  value: number
  rank: number
}

/**
 * 平台趋势数据
 */
export interface PlatformTrend {
  date: string
  new_tenants: number
  active_tenants: number
  traffic_used: number
  revenue: number
}
