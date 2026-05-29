import { beforeEach, describe, expect, it, vi } from 'vitest'

const requestMock = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  put: vi.fn(),
  delete: vi.fn()
}))

vi.mock('./request', () => ({
  default: requestMock
}))

import { getDiyPage, getDiyPageList, getThemeConfig } from './diy'
import type { DiyPage, DiyPageListResponse } from './diy'

function createPage(overrides: Partial<DiyPage> = {}): DiyPage {
  return {
    id: 'page-1',
    name: '首页',
    type: 'home',
    config: {
      page: {
        title: '首页',
        backgroundColor: '#f5f5f5',
        backgroundImage: ''
      },
      components: [],
      footer: {
        enabled: true
      }
    },
    is_published: false,
    is_home: false,
    created_at: '2026-05-29T00:00:00Z',
    updated_at: '2026-05-29T00:00:00Z',
    ...overrides
  }
}

describe('diy api', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('unwraps backend envelope when loading a DIY page', async () => {
    const page = createPage()
    requestMock.get.mockResolvedValueOnce({ code: 0, data: page })

    await expect(getDiyPage('page-1')).resolves.toEqual(page)
  })

  it('unwraps backend envelope when loading DIY page list', async () => {
    const response: DiyPageListResponse = {
      total: 1,
      page: 1,
      per_page: 10,
      data: [createPage()]
    }
    requestMock.get.mockResolvedValueOnce({ code: 0, data: response })

    await expect(getDiyPageList({ page: 1, per_page: 10 })).resolves.toEqual(response)
  })

  it('unwraps single-data backend envelope when loading DIY configs', async () => {
    const theme = {
      primaryColor: '#e93323',
      gradientColor: '#ff6b35',
      navStyle: 'gradient' as const,
      navBgColor: '#e93323',
      navTextColor: 'white' as const,
      tabBarActiveColor: '#e93323',
      tabBarInactiveColor: '#999999',
      pageBgColor: '#f5f5f5',
      cardRadius: 12,
      buttonRadius: 20,
      buttonStyle: 'gradient' as const
    }
    requestMock.get.mockResolvedValueOnce({ data: theme })

    await expect(getThemeConfig()).resolves.toEqual(theme)
  })
})
