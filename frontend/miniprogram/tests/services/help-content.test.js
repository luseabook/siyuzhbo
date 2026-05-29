import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const helpService = require('../../services/help')

describe('help service fallback content', () => {
  let originalRequest

  beforeEach(() => {
    originalRequest = global.wx.request
    global.wx.request = vi.fn(({ success }) => {
      success({ statusCode: 200, data: {} })
    })
  })

  afterEach(() => {
    global.wx.request = originalRequest
  })

  it('provides default help categories and articles when backend content is not configured', async () => {
    const categories = await helpService.getCategories()
    const articlesRes = await helpService.getArticles()

    expect(categories.length).toBeGreaterThan(0)
    expect(articlesRes.data.length).toBeGreaterThan(0)
    expect(articlesRes.total).toBe(articlesRes.data.length)
    expect(articlesRes.data.every(article => article.title && article.summary)).toBe(true)
  })

  it('supports searching local fallback articles', async () => {
    const articlesRes = await helpService.getArticles({ keyword: '隐私' })

    expect(articlesRes.data.length).toBeGreaterThan(0)
    expect(articlesRes.data.some(article => article.title.includes('隐私'))).toBe(true)
  })

  it('returns a default user agreement instead of empty content when shop config is empty', async () => {
    global.wx.request = vi.fn(({ success }) => {
      success({ statusCode: 200, data: { config: {} } })
    })

    const agreement = await helpService.getUserAgreement()

    expect(agreement.title).toBe('用户协议')
    expect(agreement.content).toContain('用户协议')
    expect(agreement.content).not.toContain('暂无')
  })

  it('returns a default privacy policy instead of empty content when shop config request fails', async () => {
    global.wx.request = vi.fn(({ success }) => {
      success({ statusCode: 500, data: { message: 'server error' } })
    })

    const privacy = await helpService.getPrivacyPolicy()

    expect(privacy.title).toBe('隐私政策')
    expect(privacy.content).toContain('隐私政策')
    expect(privacy.content).toContain('个人信息')
    expect(privacy.content).not.toContain('暂无')
  })

  it('keeps configured agreement and privacy content when backend provides it', async () => {
    global.wx.request = vi.fn(({ success }) => {
      success({
        statusCode: 200,
        data: {
          config: {
            user_agreement: '<p>自定义用户协议</p>',
            privacy_policy: '<p>自定义隐私政策</p>'
          }
        }
      })
    })

    await expect(helpService.getUserAgreement()).resolves.toEqual({
      title: '用户协议',
      content: '<p>自定义用户协议</p>'
    })
    await expect(helpService.getPrivacyPolicy()).resolves.toEqual({
      title: '隐私政策',
      content: '<p>自定义隐私政策</p>'
    })
  })
})
