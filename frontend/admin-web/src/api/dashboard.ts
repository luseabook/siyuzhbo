import request from './request'
import { tenantApi } from './tenant'
import { trafficApi } from './traffic'

// Dashboard Types
export interface PlatformStats {
  // 租户统计
  totalTenants: number
  activeTenants: number
  pendingTenants: number
  disabledTenants: number
  
  // 流量统计
  totalTraffic: number      // GB
  allocatedTraffic: number  // GB
  usedTraffic: number       // GB
  availableTraffic: number  // GB
  
  // 直播统计
  totalLiveRooms: number
  activeLiveRooms: number
  
  // 今日数据
  todayNewTenants: number
  todayTrafficUsed: number  // GB
}

export interface SMSStats {
  total: number      // 总短信条数（配额）
  used: number       // 已使用
  this_month: number // 本月使用
  percent: number    // 使用百分比
}

export interface OSSStats {
  total: number   // 总存储 GB
  used: number    // 已使用 GB
  files: number   // 文件数量
  percent: number // 使用百分比
}

export interface ResourceStats {
  sms: SMSStats
  oss: OSSStats
}

export interface TenantRankItem {
  tenantId: string
  tenantName: string
  value: number
  percent?: number
}

export interface TrafficTrend {
  date: string
  used: number      // GB
  allocated: number // GB
}

export interface RecentActivity {
  id: string
  type: 'tenant_created' | 'tenant_approved' | 'traffic_allocated' | 'config_changed' | 'admin_login'
  title: string
  description: string
  time: string
  icon?: string
  color?: string
}

export interface SystemHealth {
  database: 'healthy' | 'warning' | 'error'
  redis: 'healthy' | 'warning' | 'error'
  oss: 'healthy' | 'warning' | 'error'
  live: 'healthy' | 'warning' | 'error'
}

export interface DashboardData {
  stats: PlatformStats
  trafficRank: TenantRankItem[]
  trafficTrend: TrafficTrend[]
  recentActivities: RecentActivity[]
  systemHealth: SystemHealth
}

// Dashboard API - 聚合多个 API 数据
export const dashboardApi = {
  // 获取平台统计数据
  async getStats(): Promise<PlatformStats> {
    try {
      // 并行请求租户列表和流量概览
      const [tenantsRes, trafficRes] = await Promise.all([
        tenantApi.list({ page: 1, per_page: 1000 }),
        trafficApi.getOverview()
      ])
      
      const tenants = tenantsRes.data || []
      const activeTenants = tenants.filter(t => t.status === 'active').length
      const pendingTenants = tenants.filter(t => t.status === 'pending').length
      const disabledTenants = tenants.filter(t => t.status === 'disabled').length
      
      // 计算今日新增租户
      const today = new Date().toISOString().slice(0, 10)
      const todayNewTenants = tenants.filter(t => 
        t.created_at && t.created_at.slice(0, 10) === today
      ).length
      
      return {
        totalTenants: tenantsRes.total || tenants.length,
        activeTenants,
        pendingTenants,
        disabledTenants,
        totalTraffic: trafficRes.total_traffic || 0,
        allocatedTraffic: trafficRes.allocated_traffic || 0,
        usedTraffic: trafficRes.used_traffic || 0,
        availableTraffic: trafficRes.unallocated_traffic || 0,
        totalLiveRooms: 0,
        activeLiveRooms: 0,
        todayNewTenants,
        todayTrafficUsed: 0
      }
    } catch (error) {
      // 返回默认值
      return {
        totalTenants: 0,
        activeTenants: 0,
        pendingTenants: 0,
        disabledTenants: 0,
        totalTraffic: 0,
        allocatedTraffic: 0,
        usedTraffic: 0,
        availableTraffic: 0,
        totalLiveRooms: 0,
        activeLiveRooms: 0,
        todayNewTenants: 0,
        todayTrafficUsed: 0
      }
    }
  },

  // 获取流量使用排行
  async getTrafficRank(): Promise<TenantRankItem[]> {
    try {
      const res = await tenantApi.list({ page: 1, per_page: 10, status: 'active' })
      const tenants = res.data || []
      
      // 获取每个租户的流量使用情况
      const rankData: TenantRankItem[] = []
      for (const tenant of tenants.slice(0, 5)) {
        try {
          const traffic = await trafficApi.getTenantTraffic(tenant.id)
          rankData.push({
            tenantId: tenant.id,
            tenantName: tenant.name,
            value: traffic.used || 0,
            percent: traffic.amount > 0 ? (traffic.used / traffic.amount) * 100 : 0
          })
        } catch {
          rankData.push({
            tenantId: tenant.id,
            tenantName: tenant.name,
            value: 0,
            percent: 0
          })
        }
      }
      
      return rankData.sort((a, b) => b.value - a.value)
    } catch {
      return []
    }
  },

  // 获取系统健康状态（模拟数据，实际需要后端支持）
  async getSystemHealth(): Promise<SystemHealth> {
    return {
      database: 'healthy',
      redis: 'healthy',
      oss: 'healthy',
      live: 'healthy'
    }
  },

  // 获取资源统计（短信、OSS）
  async getResourceStats(): Promise<ResourceStats> {
    try {
      return await request.get<any, ResourceStats>('/admin/dashboard/resource-stats')
    } catch (error) {
      console.error('Failed to get resource stats:', error)
      // 返回默认值
      return {
        sms: { total: 100000, used: 0, this_month: 0, percent: 0 },
        oss: { total: 500, used: 0, files: 0, percent: 0 }
      }
    }
  }
}
