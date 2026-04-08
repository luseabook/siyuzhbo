export function sanitizeExternalLinkUrl(url: string): string {
  return url.trim()
}

export function isSupportedExternalLinkUrl(url: string): boolean {
  const sanitizedUrl = sanitizeExternalLinkUrl(url)
  if (!sanitizedUrl) {
    return false
  }

  try {
    const parsedUrl = new URL(sanitizedUrl)
    return parsedUrl.protocol === 'https:' && parsedUrl.host.length > 0
  } catch {
    return false
  }
}

export function shouldShowExternalLinkFallback(options: {
  targetUrl: string
  loadError: boolean
  platform: 'h5' | 'mp-weixin' | 'other'
}): boolean {
  const { targetUrl, loadError, platform } = options

  if (!targetUrl || loadError) {
    return true
  }

  return platform !== 'mp-weixin'
}

export function resolveExternalLinkTarget(rawUrl: string): string {
  const sanitizedRawUrl = sanitizeExternalLinkUrl(rawUrl)

  if (!sanitizedRawUrl) {
    return ''
  }

  try {
    return sanitizeExternalLinkUrl(decodeURIComponent(sanitizedRawUrl))
  } catch {
    return sanitizedRawUrl
  }
}

export function buildExternalLinkWebViewRoute(url: string): string {
  return `/pages/webview/index?url=${encodeURIComponent(sanitizeExternalLinkUrl(url))}`
}
