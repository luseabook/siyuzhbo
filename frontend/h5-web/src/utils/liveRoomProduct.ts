import { isSupportedExternalLinkUrl, sanitizeExternalLinkUrl } from './externalLink'

export interface LiveRoomProductLike {
  id: string
  product_id?: string
  product_type?: 'internal' | 'external'
  product_name?: string
  external_url?: string
  external_price?: string
  product_price?: number
}

export interface LiveRoomProductNavigationTarget {
  kind: 'internal' | 'external'
  url: string
}

export function resolveLiveRoomProductNavigation(product: LiveRoomProductLike): LiveRoomProductNavigationTarget | null {
  if (product.product_type === 'external') {
    const targetUrl = sanitizeExternalLinkUrl(product.external_url || '')
    if (!targetUrl || !isSupportedExternalLinkUrl(targetUrl)) {
      return null
    }

    return {
      kind: 'external',
      url: targetUrl,
    }
  }

  if (!product.product_id) {
    return null
  }

  return {
    kind: 'internal',
    url: `/pages/goods/detail?id=${product.product_id}`,
  }
}

export function getLiveRoomProductPriceLabel(product: LiveRoomProductLike): string {
  if (product.product_type === 'external') {
    if (product.external_price) {
      return `¥${product.external_price}`
    }
    return '查看详情'
  }

  const price = typeof product.product_price === 'number' ? product.product_price : 0
  return `¥${price}`
}
