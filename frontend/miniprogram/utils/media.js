const apiConfig = require('../config/api')

const MEDIA_FIELD_KEYS = new Set([
  'anchor_avatar',
  'avatar',
  'backgroundImage',
  'cover',
  'cover_image',
  'icon',
  'image',
  'images',
  'main_image',
  'play_url',
  'playUrl',
  'playback_url',
  'playbackUrl',
  'poster',
  'product_image',
  'rts_url',
  'rtsUrl',
  'shareImage',
  'src',
  'thumbnail',
  'user_avatar',
])

const ABSOLUTE_PREFIXES = ['http://', 'https://', 'data:', 'wxfile://', 'blob:', 'file://']
const RELATIVE_MEDIA_PREFIX = /^(assets|uploads|media|storage|streams)\//i

function getApiOrigin() {
  const baseURL = apiConfig.baseURL || ''
  const match = baseURL.match(/^[a-z]+:\/\/[^/]+/i)
  return match ? match[0] : ''
}

function normalizeMediaUrl(url) {
  if (typeof url !== 'string') {
    return url
  }

  const trimmed = url.trim()
  if (!trimmed) {
    return trimmed
  }

  if (ABSOLUTE_PREFIXES.some(prefix => trimmed.startsWith(prefix))) {
    return trimmed
  }

  if (trimmed.startsWith('//')) {
    return `https:${trimmed}`
  }

  const origin = getApiOrigin()
  if (!origin) {
    return trimmed
  }

  if (trimmed.startsWith('/')) {
    return `${origin}${trimmed}`
  }

  if (RELATIVE_MEDIA_PREFIX.test(trimmed)) {
    return `${origin}/${trimmed}`
  }

  return trimmed
}

function normalizeMediaValue(value) {
  if (Array.isArray(value)) {
    return value.map(item => {
      if (typeof item === 'string') {
        return normalizeMediaUrl(item)
      }

      if (item && typeof item === 'object') {
        return normalizeMediaFields(item)
      }

      return item
    })
  }

  if (value && typeof value === 'object') {
    return normalizeMediaFields(value)
  }

  if (typeof value === 'string') {
    return normalizeMediaUrl(value)
  }

  return value
}

function normalizeMediaFields(value) {
  if (Array.isArray(value)) {
    return value.map(item => {
      if (item && typeof item === 'object') {
        return normalizeMediaFields(item)
      }
      return item
    })
  }

  if (!value || typeof value !== 'object') {
    return value
  }

  const normalized = Array.isArray(value) ? [] : {}

  Object.keys(value).forEach((key) => {
    const currentValue = value[key]

    if (MEDIA_FIELD_KEYS.has(key)) {
      normalized[key] = normalizeMediaValue(currentValue)
      return
    }

    if (Array.isArray(currentValue)) {
      normalized[key] = currentValue.map(item => {
        if (item && typeof item === 'object') {
          return normalizeMediaFields(item)
        }
        return item
      })
      return
    }

    if (currentValue && typeof currentValue === 'object') {
      normalized[key] = normalizeMediaFields(currentValue)
      return
    }

    normalized[key] = currentValue
  })

  return normalized
}

module.exports = {
  normalizeMediaFields,
  normalizeMediaUrl,
}
