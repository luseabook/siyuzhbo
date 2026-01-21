/**
 * 图片 URL 处理工具
 */

// 静态资源 URL - 开发环境使用本地地址
const STATIC_URL = process.env.NODE_ENV === 'development' 
  ? 'http://localhost:8081' 
  : '' // 生产环境使用相对路径或 CDN

/**
 * 获取完整的图片 URL
 * 如果是相对路径，添加静态资源域名前缀
 */
export function getImageUrl(url: string | undefined | null): string {
  if (!url) return ''
  
  // 已经是完整 URL
  if (url.startsWith('http://') || url.startsWith('https://')) {
    return url
  }
  
  // 本地静态资源
  if (url.startsWith('/static/')) {
    return url
  }
  
  // 上传的图片，添加域名前缀
  if (url.startsWith('/uploads/')) {
    return STATIC_URL + url
  }
  
  // 其他相对路径
  if (url.startsWith('/')) {
    return STATIC_URL + url
  }
  
  return url
}

/**
 * 批量处理图片 URL
 */
export function getImageUrls(urls: (string | undefined | null)[]): string[] {
  return urls.map(url => getImageUrl(url)).filter(Boolean)
}

export default {
  getImageUrl,
  getImageUrls
}
