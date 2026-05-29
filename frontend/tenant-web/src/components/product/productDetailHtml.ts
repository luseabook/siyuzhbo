const PRODUCT_DETAIL_IMAGE_STYLE = [
  'max-width: 100%;',
  'width: 100%;',
  'height: auto;',
  'display: block;',
  'margin: 0 auto;',
].join(' ')

function escapeAttribute(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/"/g, '&quot;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
}

export function buildProductDetailImageHtml(url: string): string {
  return `<p><img src="${escapeAttribute(url)}" style="${PRODUCT_DETAIL_IMAGE_STYLE}" /></p>`
}

export function insertHtmlAtSelection(
  content: string,
  html: string,
  selectionStart = content.length,
  selectionEnd = selectionStart
): string {
  const start = Math.max(0, Math.min(selectionStart, content.length))
  const end = Math.max(start, Math.min(selectionEnd, content.length))

  return `${content.slice(0, start)}${html}${content.slice(end)}`
}
