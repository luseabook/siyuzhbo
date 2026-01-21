/**
 * 日期时间格式化工具
 * 
 * 注意：后端数据库使用 timestamp without time zone，存储的是本地时间（北京时间）
 * 但 Go 读取时会把它当成 UTC 时间输出，所以前端需要特殊处理
 */

/**
 * 格式化日期时间字符串
 * @param dateStr 日期字符串（可能是 UTC 格式或本地格式）
 * @param showTime 是否显示时间，默认 true
 * @returns 格式化后的日期字符串
 */
export function formatDateTime(dateStr: string | undefined | null, showTime = true): string {
  if (!dateStr) return '-'
  
  const date = new Date(dateStr)
  if (isNaN(date.getTime())) return '-'
  
  // 后端数据库存储的是本地时间（无时区），但 Go 把它当成 UTC 输出了
  // 所以我们需要获取 UTC 时间的各个部分，直接显示（不做时区转换）
  const year = date.getUTCFullYear()
  const month = String(date.getUTCMonth() + 1).padStart(2, '0')
  const day = String(date.getUTCDate()).padStart(2, '0')
  
  if (!showTime) {
    return `${year}/${month}/${day}`
  }
  
  const hour = String(date.getUTCHours()).padStart(2, '0')
  const minute = String(date.getUTCMinutes()).padStart(2, '0')
  
  return `${year}/${month}/${day} ${hour}:${minute}`
}

/**
 * 格式化日期（不含时间）
 * @param dateStr 日期字符串
 * @returns 格式化后的日期字符串
 */
export function formatDate(dateStr: string | undefined | null): string {
  return formatDateTime(dateStr, false)
}

/**
 * 格式化日期时间（含秒）
 * @param dateStr 日期字符串
 * @returns 格式化后的日期时间字符串
 */
export function formatDateTimeFull(dateStr: string | undefined | null): string {
  if (!dateStr) return '-'
  
  const date = new Date(dateStr)
  if (isNaN(date.getTime())) return '-'
  
  const year = date.getUTCFullYear()
  const month = String(date.getUTCMonth() + 1).padStart(2, '0')
  const day = String(date.getUTCDate()).padStart(2, '0')
  const hour = String(date.getUTCHours()).padStart(2, '0')
  const minute = String(date.getUTCMinutes()).padStart(2, '0')
  const second = String(date.getUTCSeconds()).padStart(2, '0')
  
  return `${year}/${month}/${day} ${hour}:${minute}:${second}`
}

/**
 * 获取相对时间描述
 * @param dateStr 日期字符串
 * @returns 相对时间描述，如 "刚刚"、"5分钟前"、"2小时前" 等
 */
export function formatRelativeTime(dateStr: string | undefined | null): string {
  if (!dateStr) return '-'
  
  const date = new Date(dateStr)
  if (isNaN(date.getTime())) return '-'
  
  // 计算时间差（使用 UTC 时间）
  const now = new Date()
  const nowUTC = Date.UTC(now.getFullYear(), now.getMonth(), now.getDate(), 
                          now.getHours(), now.getMinutes(), now.getSeconds())
  const dateUTC = date.getTime()
  const diff = nowUTC - dateUTC
  
  const seconds = Math.floor(diff / 1000)
  const minutes = Math.floor(seconds / 60)
  const hours = Math.floor(minutes / 60)
  const days = Math.floor(hours / 24)
  
  if (seconds < 60) return '刚刚'
  if (minutes < 60) return `${minutes}分钟前`
  if (hours < 24) return `${hours}小时前`
  if (days < 7) return `${days}天前`
  
  return formatDateTime(dateStr)
}
