const { normalizeMediaUrl } = require('./media')

const PRODUCT_IMAGE_STYLE = {
  'max-width': '100%',
  width: '100%',
  height: 'auto',
  display: 'block',
  margin: '0 auto',
}

function parseStyle(style) {
  const declarations = new Map()

  style
    .split(';')
    .map((item) => item.trim())
    .filter(Boolean)
    .forEach((item) => {
      const separatorIndex = item.indexOf(':')
      if (separatorIndex === -1) return

      const property = item.slice(0, separatorIndex).trim()
      const value = item.slice(separatorIndex + 1).trim()
      if (property && value) {
        declarations.set(property, value)
      }
    })

  return declarations
}

function serializeStyle(declarations) {
  return Array.from(declarations.entries())
    .map(([property, value]) => `${property}: ${value};`)
    .join(' ')
}

function removeSizeAttributes(attributes) {
  return attributes.replace(/\s(?:width|height)\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)/gi, '')
}

function normalizeImageSrcAttribute(attributes) {
  return attributes.replace(/\ssrc\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))/i, (_match, doubleQuoted, singleQuoted, unquoted) => {
    const rawUrl = doubleQuoted || singleQuoted || unquoted || ''
    const normalizedUrl = normalizeMediaUrl(rawUrl)
    const quote = singleQuoted !== undefined ? "'" : '"'

    return ` src=${quote}${normalizedUrl}${quote}`
  })
}

function upsertForcedImageStyle(attributes) {
  const cleanedAttributes = normalizeImageSrcAttribute(removeSizeAttributes(attributes))
  const styleMatch = cleanedAttributes.match(/\sstyle=(['"])(.*?)\1/i)
  const declarations = styleMatch ? parseStyle(styleMatch[2]) : new Map()

  Object.entries(PRODUCT_IMAGE_STYLE).forEach(([property, value]) => {
    declarations.set(property, value)
  })

  const style = serializeStyle(declarations)

  if (!styleMatch) {
    return `${cleanedAttributes} style="${style}"`
  }

  return cleanedAttributes.replace(styleMatch[0], ` style="${style}"`)
}

function formatProductDescriptionRichText(html) {
  if (!html) {
    return ''
  }

  return html.replace(/<img\b([^>]*?)(\/?)>/gi, (_match, attributes = '', selfClosing = '') => {
    const updatedAttributes = upsertForcedImageStyle(attributes)
    return `<img${updatedAttributes}${selfClosing}>`
  })
}

module.exports = {
  formatProductDescriptionRichText,
}
