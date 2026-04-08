import assert from 'node:assert/strict'
import test from 'node:test'

import {
  buildExternalLinkWebViewRoute,
  isSupportedExternalLinkUrl,
  shouldShowExternalLinkFallback,
  resolveExternalLinkTarget,
  sanitizeExternalLinkUrl,
} from './externalLink.ts'

test('buildExternalLinkWebViewRoute encodes the external target url', () => {
  const route = buildExternalLinkWebViewRoute('https://example.com/product?id=1&sku=blue')

  assert.equal(
    route,
    '/pages/webview/index?url=https%3A%2F%2Fexample.com%2Fproduct%3Fid%3D1%26sku%3Dblue',
  )
})

test('sanitizeExternalLinkUrl trims leading and trailing whitespace', () => {
  assert.equal(
    sanitizeExternalLinkUrl('  https://example.com/product?id=1  '),
    'https://example.com/product?id=1',
  )
})

test('resolveExternalLinkTarget falls back to the raw url when decoding fails', () => {
  assert.equal(
    resolveExternalLinkTarget('https://example.com/product?title=100% cotton'),
    'https://example.com/product?title=100% cotton',
  )
})

test('isSupportedExternalLinkUrl only accepts https urls with hosts', () => {
  assert.equal(isSupportedExternalLinkUrl('https://example.com/product'), true)
  assert.equal(isSupportedExternalLinkUrl('http://example.com/product'), false)
  assert.equal(isSupportedExternalLinkUrl('javascript:alert(1)'), false)
  assert.equal(isSupportedExternalLinkUrl('/relative/path'), false)
})

test('shouldShowExternalLinkFallback shows fallback on H5 when target url exists', () => {
  assert.equal(
    shouldShowExternalLinkFallback({
      targetUrl: 'https://example.com/product',
      loadError: false,
      platform: 'h5',
    }),
    true,
  )
})
