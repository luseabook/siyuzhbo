/**
 * 装修组件 type 的拼写归一化。
 *
 * 历史包袱（已核实）：租户端装修编辑器内部用 camelCase
 * （richText / productList / categoryNav / imageAd），而 H5 的渲染判断、
 * 后端金刚区过滤、原生小程序归一化后的写法都是 kebab-case
 * （rich-text / product-list / category-nav / image-ad）。
 *
 * 编辑器曾把这套 camelCase 直接存库，导致 H5 首页的装修渲染整体匹配不上，
 * 于是被改成「暂时不使用DIY配置，使用默认布局」（见 pages/index/index.vue）。
 *
 * 现在租户端写入侧统一为 kebab-case（tenant-web/src/components/diy/wireFormat.ts），
 * 但存量数据里两种写法都存在，所以读取侧统一在这里归一化后再匹配。
 */
export function normalizeDiyType(type: string): string {
  if (!type) return ''
  if (!/[A-Z]/.test(type)) return type
  return type.replace(/([a-z0-9])([A-Z])/g, '$1-$2').toLowerCase()
}

/** 把接口返回的组件列表统一成 kebab-case type，供模板匹配 */
export function normalizeDiyComponents<T extends { type: string }>(components: readonly T[] | undefined): T[] {
  return (components ?? []).map(component => ({ ...component, type: normalizeDiyType(component.type) }))
}

/**
 * 取公告文案。
 *
 * H5 组件读 `content: string[]`，但编辑器历史数据写的是 `notices: [{ text, link }]`，
 * 两种写法都要能渲染，否则公告组件永远空白。
 */
export function normalizeNoticeContent(props: Record<string, any> | undefined | null): string[] {
  const source = props ?? {}
  if (Array.isArray(source.content)) {
    return source.content
  }
  if (Array.isArray(source.notices)) {
    return source.notices
      .map((item: any) => (typeof item === 'string' ? item : item?.text ?? ''))
      .filter((text: string) => Boolean(text))
  }
  return []
}
