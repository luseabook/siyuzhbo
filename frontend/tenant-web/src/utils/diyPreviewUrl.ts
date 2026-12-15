import type { Router } from 'vue-router'

/**
 * 生成装修页面的真机预览地址。
 *
 * 此前编辑器的「扫码预览 / 在新窗口打开」指向 `${origin}/h5/preview?page=<id>`，
 * 而 h5-web 并不存在 /h5/preview 这个页面（pages.json 里没有），
 * 于是扫码和新窗口预览一直是打不开的。
 *
 * 现在指向租户端后台自带的独立预览路由（/tenant/diy/preview/:id）：
 * 同一应用、同一登录态，读的是 operator 接口，草稿页也能预览。
 */
export function buildDiyPreviewUrl(router: Router, pageId: string | undefined | null): string {
  if (!pageId || pageId === '0') return ''
  const { href } = router.resolve({ name: 'DiyPreview', params: { id: pageId } })
  return new URL(href, window.location.origin).href
}
