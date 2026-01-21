// config/constants.js - 常量定义

module.exports = {
  // 订单状态 - 与后端保持一致
  ORDER_STATUS: {
    PENDING_PAYMENT: 'pending',      // 待付款
    PENDING_SHIPMENT: 'paid',        // 待发货（已付款）
    SHIPPED: 'shipped',              // 待收货
    COMPLETED: 'completed',          // 已完成
    CANCELLED: 'cancelled',          // 已取消
    REFUNDING: 'refunding',          // 退款中
    REFUNDED: 'refunded'             // 已退款
  },

  ORDER_STATUS_TEXT: {
    pending: '待付款',
    paid: '待发货',
    shipped: '待收货',
    completed: '已完成',
    cancelled: '已取消',
    refunding: '退款中',
    refunded: '已退款',
    refund: '退款/售后'
  },

  // 直播状态
  LIVE_STATUS: {
    PENDING: 'pending',
    LIVE: 'live',
    ENDED: 'ended'
  },

  LIVE_STATUS_TEXT: {
    pending: '预告',
    live: '直播中',
    ended: '已结束'
  },

  // 反馈类型
  FEEDBACK_TYPE: {
    SUGGESTION: 'suggestion',
    BUG: 'bug',
    COMPLAINT: 'complaint',
    OTHER: 'other'
  },

  FEEDBACK_TYPE_TEXT: {
    suggestion: '建议',
    bug: 'Bug反馈',
    complaint: '投诉',
    other: '其他'
  },

  // 反馈状态
  FEEDBACK_STATUS: {
    PENDING: 'pending',
    PROCESSING: 'processing',
    REPLIED: 'replied',
    CLOSED: 'closed'
  },

  FEEDBACK_STATUS_TEXT: {
    pending: '待处理',
    processing: '处理中',
    replied: '已回复',
    closed: '已关闭'
  },

  // 分销佣金状态
  COMMISSION_STATUS: {
    PENDING: 'pending',
    SETTLED: 'settled',
    CANCELLED: 'cancelled'
  },

  COMMISSION_STATUS_TEXT: {
    pending: '待结算',
    settled: '已结算',
    cancelled: '已取消'
  },

  // 提现状态
  WITHDRAW_STATUS: {
    PENDING: 'pending',
    APPROVED: 'approved',
    REJECTED: 'rejected',
    COMPLETED: 'completed'
  },

  WITHDRAW_STATUS_TEXT: {
    pending: '审核中',
    approved: '已通过',
    rejected: '已拒绝',
    completed: '已完成'
  },

  // 性别
  GENDER: {
    SECRET: 0,
    MALE: 1,
    FEMALE: 2
  },

  GENDER_TEXT: {
    0: '保密',
    1: '男',
    2: '女'
  },

  // 存储键名
  STORAGE_KEYS: {
    TOKEN: 'token',
    USER_INFO: 'userInfo',
    PENDING_SPREAD_ID: 'pending_spread_id',
    SEARCH_HISTORY: 'search_history'
  },

  // 分页配置
  PAGE_SIZE: 10,

  // 图片上传限制
  IMAGE_UPLOAD: {
    MAX_COUNT: 9,
    MAX_SIZE: 10 * 1024 * 1024 // 10MB
  }
}
