/**
 * 微信客诉管理 Store
 * 
 * 功能：
 * - 投诉列表状态管理
 * - 投诉详情状态管理
 * - 统计数据状态管理
 * - 未读数量状态管理
 * - 筛选条件状态管理
 * 
 * Requirements: 1.1, 6.1
 */

import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type {
  Complaint,
  ComplaintDetail,
  ComplaintFilter,
  ComplaintStatistics,
  NegotiationRecord,
  BatchResult,
  StatisticsFilter
} from '@/api/complaint'
import {
  getComplaintList,
  getComplaintDetail,
  getNegotiationHistory,
  responseToComplaint,
  completeComplaint,
  assignComplaint,
  batchResponse,
  batchComplete,
  getStatistics,
  exportComplaints,
  initiateRefund,
  getUnreadCount,
  markAsRead,
  getNotifications,
  markNotificationAsRead,
  markAllNotificationsAsRead,
  type ComplaintNotification
} from '@/api/complaint'

export const useComplaintStore = defineStore('complaint', () => {
  // ============ 状态 ============
  
  /** 投诉列表 */
  const complaints = ref<Complaint[]>([])
  
  /** 当前投诉详情 */
  const currentComplaint = ref<ComplaintDetail | null>(null)
  
  /** 当前投诉的协商历史 */
  const negotiationHistory = ref<NegotiationRecord[]>([])
  
  /** 统计数据 */
  const statistics = ref<ComplaintStatistics | null>(null)
  
  /** 未读投诉数量 */
  const unreadCount = ref(0)
  
  /** 通知列表 */
  const notifications = ref<ComplaintNotification[]>([])
  
  /** 通知加载状态 */
  const notificationsLoading = ref(false)
  
  /** 加载状态 */
  const loading = ref(false)
  
  /** 详情加载状态 */
  const detailLoading = ref(false)
  
  /** 统计加载状态 */
  const statisticsLoading = ref(false)
  
  /** 当前筛选条件 */
  const filter = ref<ComplaintFilter>({
    page: 1,
    per_page: 20
  })
  
  /** 总数 */
  const total = ref(0)
  
  /** 选中的投诉ID列表（用于批量操作） */
  const selectedIds = ref<string[]>([])
  
  /** 错误信息 */
  const error = ref<string | null>(null)

  // ============ 计算属性 ============
  
  /** 待处理投诉数量 */
  const pendingCount = computed(() => statistics.value?.pending_count ?? 0)
  
  /** 处理中投诉数量 */
  const processingCount = computed(() => statistics.value?.processing_count ?? 0)
  
  /** 已处理投诉数量 */
  const processedCount = computed(() => statistics.value?.processed_count ?? 0)
  
  /** SLA预警数量 */
  const slaAtRiskCount = computed(() => statistics.value?.sla_at_risk_count ?? 0)
  
  /** SLA超时数量 */
  const slaBreachedCount = computed(() => statistics.value?.sla_breached_count ?? 0)
  
  /** SLA合规率 */
  const slaComplianceRate = computed(() => statistics.value?.sla_compliance_rate ?? 0)
  
  /** 是否有选中的投诉 */
  const hasSelected = computed(() => selectedIds.value.length > 0)
  
  /** 选中数量 */
  const selectedCount = computed(() => selectedIds.value.length)
  
  /** 是否可以批量操作（最多50条） */
  const canBatchOperate = computed(() => selectedIds.value.length > 0 && selectedIds.value.length <= 50)

  // ============ Actions ============
  
  /**
   * 获取投诉列表
   * Requirements: 1.1, 1.2, 1.3, 1.6
   */
  async function fetchComplaints(newFilter?: ComplaintFilter): Promise<void> {
    loading.value = true
    error.value = null
    
    try {
      // 合并筛选条件
      if (newFilter) {
        filter.value = { ...filter.value, ...newFilter }
      }
      
      const response = await getComplaintList(filter.value)
      complaints.value = response.data
      total.value = response.total
      
      // 更新分页信息
      if (response.page) {
        filter.value.page = response.page
      }
      if (response.per_page) {
        filter.value.per_page = response.per_page
      }
    } catch (err) {
      error.value = err instanceof Error ? err.message : '获取投诉列表失败'
      throw err
    } finally {
      loading.value = false
    }
  }
  
  /**
   * 获取投诉详情
   * Requirements: 2.1
   */
  async function fetchComplaintDetail(id: string): Promise<void> {
    detailLoading.value = true
    error.value = null
    
    try {
      currentComplaint.value = await getComplaintDetail(id)
    } catch (err) {
      error.value = err instanceof Error ? err.message : '获取投诉详情失败'
      throw err
    } finally {
      detailLoading.value = false
    }
  }
  
  /**
   * 获取协商历史
   * Requirements: 3.1, 3.2, 3.3
   */
  async function fetchNegotiationHistory(id: string): Promise<void> {
    detailLoading.value = true
    error.value = null
    
    try {
      const response = await getNegotiationHistory(id)
      negotiationHistory.value = response.data
    } catch (err) {
      error.value = err instanceof Error ? err.message : '获取协商历史失败'
      throw err
    } finally {
      detailLoading.value = false
    }
  }
  
  /**
   * 回复投诉
   * Requirements: 4.1, 4.2, 4.3, 4.4
   */
  async function submitResponse(id: string, content: string): Promise<void> {
    loading.value = true
    error.value = null
    
    try {
      await responseToComplaint(id, { response_content: content })
      
      // 刷新协商历史
      await fetchNegotiationHistory(id)
      
      // 刷新投诉详情
      await fetchComplaintDetail(id)
    } catch (err) {
      error.value = err instanceof Error ? err.message : '回复投诉失败'
      throw err
    } finally {
      loading.value = false
    }
  }
  
  /**
   * 标记投诉完成
   * Requirements: 5.1, 5.2, 5.3
   */
  async function markComplete(id: string): Promise<void> {
    loading.value = true
    error.value = null
    
    try {
      await completeComplaint(id)
      
      // 刷新投诉详情
      await fetchComplaintDetail(id)
      
      // 刷新列表
      await fetchComplaints()
    } catch (err) {
      error.value = err instanceof Error ? err.message : '标记完成失败'
      throw err
    } finally {
      loading.value = false
    }
  }
  
  /**
   * 分配投诉
   * Requirements: 8.4
   */
  async function assignToOperator(id: string, operatorId: string): Promise<void> {
    loading.value = true
    error.value = null
    
    try {
      await assignComplaint(id, { operator_id: operatorId })
      
      // 刷新投诉详情
      await fetchComplaintDetail(id)
      
      // 刷新列表
      await fetchComplaints()
    } catch (err) {
      error.value = err instanceof Error ? err.message : '分配投诉失败'
      throw err
    } finally {
      loading.value = false
    }
  }
  
  /**
   * 批量回复
   * Requirements: 10.1, 10.2, 10.4, 10.5
   */
  async function submitBatchResponse(content: string): Promise<BatchResult> {
    loading.value = true
    error.value = null
    
    try {
      const result = await batchResponse({
        complaint_ids: selectedIds.value,
        response_content: content
      })
      
      // 清空选中
      selectedIds.value = []
      
      // 刷新列表
      await fetchComplaints()
      
      return result
    } catch (err) {
      error.value = err instanceof Error ? err.message : '批量回复失败'
      throw err
    } finally {
      loading.value = false
    }
  }
  
  /**
   * 批量完成
   * Requirements: 10.3
   */
  async function submitBatchComplete(): Promise<BatchResult> {
    loading.value = true
    error.value = null
    
    try {
      const result = await batchComplete({
        complaint_ids: selectedIds.value
      })
      
      // 清空选中
      selectedIds.value = []
      
      // 刷新列表
      await fetchComplaints()
      
      return result
    } catch (err) {
      error.value = err instanceof Error ? err.message : '批量完成失败'
      throw err
    } finally {
      loading.value = false
    }
  }
  
  /**
   * 获取统计数据
   * Requirements: 6.1, 6.2, 6.4, 6.5
   */
  async function fetchStatistics(statsFilter?: StatisticsFilter): Promise<void> {
    statisticsLoading.value = true
    error.value = null
    
    try {
      statistics.value = await getStatistics(statsFilter)
    } catch (err) {
      error.value = err instanceof Error ? err.message : '获取统计数据失败'
      throw err
    } finally {
      statisticsLoading.value = false
    }
  }
  
  /**
   * 导出投诉数据
   * Requirements: 11.1, 11.2, 11.3, 11.4
   */
  async function exportData(exportFilter?: ComplaintFilter): Promise<void> {
    loading.value = true
    error.value = null
    
    try {
      const filterToUse = exportFilter || filter.value
      const response = await exportComplaints(filterToUse)
      
      // 创建并下载Excel文件
      const blob = new Blob([JSON.stringify(response.data)], { type: 'application/json' })
      const url = window.URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = `complaints_export_${new Date().toISOString().slice(0, 10)}.json`
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
      window.URL.revokeObjectURL(url)
    } catch (err) {
      error.value = err instanceof Error ? err.message : '导出数据失败'
      throw err
    } finally {
      loading.value = false
    }
  }
  
  /**
   * 发起退款
   * Requirements: 12.1, 12.2, 12.3, 12.4, 12.5
   */
  async function submitRefund(complaintId: string, orderId: string): Promise<void> {
    loading.value = true
    error.value = null
    
    try {
      await initiateRefund(complaintId, { order_id: orderId })
      
      // 刷新投诉详情
      await fetchComplaintDetail(complaintId)
    } catch (err) {
      error.value = err instanceof Error ? err.message : '发起退款失败'
      throw err
    } finally {
      loading.value = false
    }
  }
  
  /**
   * 刷新未读数量
   * Requirements: 7.4
   */
  async function refreshUnreadCount(): Promise<void> {
    try {
      const response = await getUnreadCount()
      unreadCount.value = response.unread_count
    } catch (err) {
      // 静默失败，不影响其他功能
      console.error('获取未读数量失败:', err)
    }
  }
  
  /**
   * 标记投诉为已读
   */
  async function markComplaintAsRead(id: string): Promise<void> {
    try {
      await markAsRead(id)
      
      // 更新未读数量
      if (unreadCount.value > 0) {
        unreadCount.value--
      }
      
      // 更新当前投诉的已读状态
      if (currentComplaint.value && currentComplaint.value.id === id) {
        currentComplaint.value.is_read = true
      }
      
      // 更新列表中的已读状态
      const complaint = complaints.value.find(c => c.id === id)
      if (complaint) {
        complaint.is_read = true
      }
    } catch (err) {
      console.error('标记已读失败:', err)
    }
  }
  
  /**
   * 获取通知列表
   * Requirements: 7.1, 7.2, 7.3
   */
  async function fetchNotifications(): Promise<void> {
    notificationsLoading.value = true
    try {
      const response = await getNotifications({ page: 1, per_page: 20 })
      notifications.value = response.data
      unreadCount.value = response.unread_count
    } catch (err) {
      console.error('获取通知失败:', err)
    } finally {
      notificationsLoading.value = false
    }
  }
  
  /**
   * 标记单个通知为已读
   */
  async function markNotificationRead(notificationId: string): Promise<void> {
    try {
      await markNotificationAsRead(notificationId)
      
      // 更新通知列表中的已读状态
      const notification = notifications.value.find(n => n.id === notificationId)
      if (notification && !notification.is_read) {
        notification.is_read = true
        if (unreadCount.value > 0) {
          unreadCount.value--
        }
      }
    } catch (err) {
      console.error('标记通知已读失败:', err)
    }
  }
  
  /**
   * 标记所有通知为已读
   */
  async function markAllNotificationsRead(): Promise<void> {
    try {
      await markAllNotificationsAsRead()
      notifications.value.forEach(n => n.is_read = true)
      unreadCount.value = 0
    } catch (err) {
      console.error('标记所有通知已读失败:', err)
      throw err
    }
  }
  
  // ============ 选择操作 ============
  
  /**
   * 选中/取消选中投诉
   */
  function toggleSelect(id: string): void {
    const index = selectedIds.value.indexOf(id)
    if (index === -1) {
      selectedIds.value.push(id)
    } else {
      selectedIds.value.splice(index, 1)
    }
  }
  
  /**
   * 全选/取消全选
   */
  function toggleSelectAll(): void {
    if (selectedIds.value.length === complaints.value.length) {
      selectedIds.value = []
    } else {
      selectedIds.value = complaints.value.map(c => c.id)
    }
  }
  
  /**
   * 清空选中
   */
  function clearSelection(): void {
    selectedIds.value = []
  }
  
  /**
   * 检查是否选中
   */
  function isSelected(id: string): boolean {
    return selectedIds.value.includes(id)
  }
  
  // ============ 筛选操作 ============
  
  /**
   * 更新筛选条件
   */
  function updateFilter(newFilter: Partial<ComplaintFilter>): void {
    filter.value = { ...filter.value, ...newFilter }
  }
  
  /**
   * 重置筛选条件
   */
  function resetFilter(): void {
    filter.value = {
      page: 1,
      per_page: 20
    }
  }
  
  /**
   * 设置页码
   */
  function setPage(page: number): void {
    filter.value.page = page
  }
  
  /**
   * 设置每页数量
   */
  function setPageSize(size: number): void {
    filter.value.per_page = size
    filter.value.page = 1 // 重置到第一页
  }
  
  // ============ 清理操作 ============
  
  /**
   * 清空当前投诉详情
   */
  function clearCurrentComplaint(): void {
    currentComplaint.value = null
    negotiationHistory.value = []
  }
  
  /**
   * 清空错误信息
   */
  function clearError(): void {
    error.value = null
  }
  
  /**
   * 重置所有状态
   */
  function reset(): void {
    complaints.value = []
    currentComplaint.value = null
    negotiationHistory.value = []
    statistics.value = null
    unreadCount.value = 0
    notifications.value = []
    notificationsLoading.value = false
    loading.value = false
    detailLoading.value = false
    statisticsLoading.value = false
    filter.value = { page: 1, per_page: 20 }
    total.value = 0
    selectedIds.value = []
    error.value = null
  }

  return {
    // 状态
    complaints,
    currentComplaint,
    negotiationHistory,
    statistics,
    unreadCount,
    notifications,
    notificationsLoading,
    loading,
    detailLoading,
    statisticsLoading,
    filter,
    total,
    selectedIds,
    error,
    
    // 计算属性
    pendingCount,
    processingCount,
    processedCount,
    slaAtRiskCount,
    slaBreachedCount,
    slaComplianceRate,
    hasSelected,
    selectedCount,
    canBatchOperate,
    
    // Actions
    fetchComplaints,
    fetchComplaintDetail,
    fetchNegotiationHistory,
    submitResponse,
    markComplete,
    assignToOperator,
    submitBatchResponse,
    submitBatchComplete,
    fetchStatistics,
    exportData,
    submitRefund,
    refreshUnreadCount,
    markComplaintAsRead,
    fetchNotifications,
    markNotificationRead,
    markAllNotificationsRead,
    
    // 选择操作
    toggleSelect,
    toggleSelectAll,
    clearSelection,
    isSelected,
    
    // 筛选操作
    updateFilter,
    resetFilter,
    setPage,
    setPageSize,
    
    // 清理操作
    clearCurrentComplaint,
    clearError,
    reset
  }
})
