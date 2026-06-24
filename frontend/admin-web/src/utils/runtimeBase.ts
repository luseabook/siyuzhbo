export function getAdminRouterBase(hostname: string): string {
  return hostname === 'admin.1e1e.cn' ? '/' : '/admin/'
}
