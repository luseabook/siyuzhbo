export function getTenantHeaderValue(
  search: string,
  storage: Pick<Map<string, string>, 'get'>
): string {
  const params = new URLSearchParams(search)
  const queryTenantId = params.get('tenant_id')

  if (queryTenantId) {
    return queryTenantId
  }

  return storage.get('tenant_id') || ''
}
