import assert from 'node:assert/strict'
import test from 'node:test'

import {
  formatAgreementRichText,
  formatDiyRichText,
  formatHelpArticleRichText,
} from './richText.ts'

test('formatHelpArticleRichText injects article styles for paragraph and image tags', () => {
  const html = '<p>hello</p><img src="https://example.com/a.png">'

  const formatted = formatHelpArticleRichText(html)

  assert.match(formatted, /<p[^>]*style="[^"]*margin: 16rpx 0;[^"]*">hello<\/p>/)
  assert.match(formatted, /<img[^>]*style="[^"]*max-width: 100%;[^"]*"[^>]*>/)
})

test('formatHelpArticleRichText preserves existing inline styles', () => {
  const html = '<p style="color: red;">hello</p>'

  const formatted = formatHelpArticleRichText(html)

  assert.match(formatted, /style="[^"]*margin: 16rpx 0;[^"]*color: red;[^"]*"/)
})

test('formatDiyRichText leaves empty input unchanged', () => {
  assert.equal(formatDiyRichText(''), '')
})

test('help article formatting keeps paragraph alignment untouched and uses neutral blockquotes', () => {
  const html = '<p>body</p><blockquote>note</blockquote>'

  const formatted = formatHelpArticleRichText(html)

  assert.doesNotMatch(formatted, /text-align: justify;/)
  assert.match(formatted, /border-left: 4rpx solid #ddd;/)
})

test('agreement formatting keeps justified paragraphs and orange blockquotes', () => {
  const html = '<p>body</p><blockquote>note</blockquote>'

  const formatted = formatAgreementRichText(html)

  assert.match(formatted, /text-align: justify;/)
  assert.match(formatted, /border-left: 4rpx solid #ff6b35;/)
})
