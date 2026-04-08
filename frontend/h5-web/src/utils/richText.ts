const COMMON_ARTICLE_TAG_STYLES: Record<string, string> = {
  h1: 'font-size: 36rpx; margin: 32rpx 0 16rpx; font-weight: bold;',
  h2: 'font-size: 32rpx; margin: 28rpx 0 14rpx; font-weight: bold;',
  h3: 'font-size: 30rpx; margin: 24rpx 0 12rpx; font-weight: bold;',
  h4: 'font-size: 28rpx; margin: 20rpx 0 10rpx; font-weight: bold;',
  img: 'max-width: 100%; height: auto; border-radius: 8rpx; margin: 16rpx 0;',
  ul: 'padding-left: 32rpx; margin: 16rpx 0;',
  ol: 'padding-left: 32rpx; margin: 16rpx 0;',
  li: 'margin: 8rpx 0;',
  a: 'color: #ff6b35; text-decoration: underline;',
  strong: 'font-weight: bold;',
  b: 'font-weight: bold;',
  em: 'font-style: italic;',
  i: 'font-style: italic;',
  code: 'background: #f5f5f5; padding: 4rpx 8rpx; border-radius: 4rpx; font-family: monospace;',
  pre: 'background: #f5f5f5; padding: 16rpx; border-radius: 8rpx; overflow-x: auto;',
  table: 'width: 100%; border-collapse: collapse; margin: 16rpx 0;',
  th: 'border: 1rpx solid #ddd; padding: 12rpx; text-align: left; background: #f5f5f5; font-weight: bold;',
  td: 'border: 1rpx solid #ddd; padding: 12rpx; text-align: left;',
}

const HELP_ARTICLE_TAG_STYLES: Record<string, string> = {
  ...COMMON_ARTICLE_TAG_STYLES,
  p: 'margin: 16rpx 0;',
  blockquote: 'padding: 16rpx 24rpx; background: #f9f9f9; border-left: 4rpx solid #ddd; margin: 16rpx 0; color: #666;',
}

const AGREEMENT_TAG_STYLES: Record<string, string> = {
  ...COMMON_ARTICLE_TAG_STYLES,
  p: 'margin: 16rpx 0; text-align: justify;',
  blockquote: 'padding: 16rpx 24rpx; background: #f9f9f9; border-left: 4rpx solid #ff6b35; margin: 16rpx 0; color: #666;',
}

const DIY_TAG_STYLES: Record<string, string> = {
  img: 'max-width: 100%; height: auto;',
}

function parseStyleDeclarations(style: string): Map<string, string> {
  const declarations = new Map<string, string>()

  style
    .split(';')
    .map((item) => item.trim())
    .filter(Boolean)
    .forEach((item) => {
      const separatorIndex = item.indexOf(':')
      if (separatorIndex === -1) {
        return
      }

      const property = item.slice(0, separatorIndex).trim()
      const value = item.slice(separatorIndex + 1).trim()

      if (!property || !value) {
        return
      }

      declarations.set(property, value)
    })

  return declarations
}

function mergeStyleDeclarations(injectedStyle: string, existingStyle: string): string {
  const merged = parseStyleDeclarations(injectedStyle)
  const existing = parseStyleDeclarations(existingStyle)

  existing.forEach((value, property) => {
    merged.set(property, value)
  })

  return Array.from(merged.entries())
    .map(([property, value]) => `${property}: ${value};`)
    .join(' ')
}

function upsertStyleAttribute(attributes: string, injectedStyle: string): string {
  const styleMatch = attributes.match(/\sstyle=(['"])(.*?)\1/i)

  if (!styleMatch) {
    return `${attributes} style="${injectedStyle}"`
  }

  const mergedStyle = mergeStyleDeclarations(injectedStyle, styleMatch[2])
  return attributes.replace(styleMatch[0], ` style="${mergedStyle}"`)
}

function injectInlineStyles(html: string, tagStyles: Record<string, string>): string {
  return Object.entries(tagStyles).reduce((content, [tag, style]) => {
    const pattern = new RegExp(`<${tag}\\b([^>]*?)(/?)>`, 'gi')

    return content.replace(pattern, (_match, attributes = '', selfClosing = '') => {
      const updatedAttributes = upsertStyleAttribute(attributes, style)
      return `<${tag}${updatedAttributes}${selfClosing}>`
    })
  }, html)
}

function formatRichText(html: string, tagStyles: Record<string, string>): string {
  if (!html) {
    return ''
  }

  return injectInlineStyles(html, tagStyles)
}

export function formatHelpArticleRichText(html: string): string {
  return formatRichText(html, HELP_ARTICLE_TAG_STYLES)
}

export function formatAgreementRichText(html: string): string {
  return formatRichText(html, AGREEMENT_TAG_STYLES)
}

export function formatDiyRichText(html: string): string {
  return formatRichText(html, DIY_TAG_STYLES)
}
