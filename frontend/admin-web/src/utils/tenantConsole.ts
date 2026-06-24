export function buildTenantConsoleUrl(origin: string, tenantId: string): string {
  const currentUrl = new URL(origin)
  const tenantUrl = new URL(currentUrl.origin)

  if (tenantUrl.hostname === 'localhost' && tenantUrl.port === '3000') {
    tenantUrl.port = '3001'
  } else if (tenantUrl.hostname.startsWith('admin.')) {
    tenantUrl.hostname = tenantUrl.hostname.replace(/^admin\./, 'saas.')
  }

  tenantUrl.pathname = '/tenant/login'
  tenantUrl.search = ''
  tenantUrl.hash = ''
  tenantUrl.searchParams.set('tenant_id', tenantId)

  return tenantUrl.toString()
}
