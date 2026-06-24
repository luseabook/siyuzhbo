export function buildLoginPath(basePath: string): string {
  if (basePath === '/' || basePath === '') {
    return '/login'
  }

  const normalizedBase = basePath.endsWith('/') ? basePath.slice(0, -1) : basePath
  return `${normalizedBase}/login`
}

export function buildLoginRedirectUrl(basePath: string, currentPath: string): string {
  return `${buildLoginPath(basePath)}?redirect=${encodeURIComponent(currentPath)}`
}
