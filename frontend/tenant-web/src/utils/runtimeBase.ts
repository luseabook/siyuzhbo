export function getTenantRouterBase(hostname: string): string {
  return hostname === 'saas.1e1e.cn' ? '/' : '/tenant/'
}
