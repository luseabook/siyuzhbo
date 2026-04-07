import request from './request'

// 导出 API — 通过 Blob 下载 Excel

export async function exportOrders(params?: Record<string, any>) {
  const res = await request.post('/operator/export/orders', params || {}, { responseType: 'blob' })
  await handleBlobResponse(res as unknown as Blob, `订单导出_${timestamp()}.xlsx`)
}

export async function exportUsers(params?: Record<string, any>) {
  const res = await request.post('/operator/export/users', params || {}, { responseType: 'blob' })
  await handleBlobResponse(res as unknown as Blob, `用户导出_${timestamp()}.xlsx`)
}

export async function exportProducts(params?: Record<string, any>) {
  const res = await request.post('/operator/export/products', params || {}, { responseType: 'blob' })
  await handleBlobResponse(res as unknown as Blob, `商品导出_${timestamp()}.xlsx`)
}

export async function exportCommissions(params?: Record<string, any>) {
  const res = await request.post('/operator/export/commissions', params || {}, { responseType: 'blob' })
  await handleBlobResponse(res as unknown as Blob, `佣金导出_${timestamp()}.xlsx`)
}

function timestamp() {
  return new Date().toISOString().slice(0, 19).replace(/[-:T]/g, '')
}

/**
 * 处理 Blob 响应：
 * - 当后端返回 JSON 错误时（Content-Type 为 application/json），解析并抛出错误
 * - 正常返回 Excel 文件时触发下载
 */
async function handleBlobResponse(blob: Blob, filename: string) {
  // 后端返回错误时，Blob 的 type 为 application/json
  if (blob.type && blob.type.includes('application/json')) {
    const text = await blob.text()
    let msg = '导出失败'
    try {
      const json = JSON.parse(text)
      msg = json.error || json.message || msg
    } catch { /* ignore */ }
    throw new Error(msg)
  }
  downloadBlob(blob, filename)
}

function downloadBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
}

