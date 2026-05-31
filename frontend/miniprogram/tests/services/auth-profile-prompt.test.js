import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

describe('auth profile prompt state', () => {
  let authService

  beforeEach(() => {
    global.resetMockStorage()
    vi.useRealTimers()
    delete require.cache[require.resolve('../../services/auth')]
    authService = require('../../services/auth')
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('marks a pending profile prompt for incomplete users', () => {
    authService.markPendingUserInfoPrompt({
      id: 'user-1',
      nickname: '微信用户',
      avatar: '',
      phone: '',
    })

    expect(global.getMockStorage('pending_user_info_prompt')).toBe(true)
  })

  it('does not mark a pending profile prompt for complete users', () => {
    authService.markPendingUserInfoPrompt({
      id: 'user-1',
      nickname: '罗伯特',
      avatar: 'https://example.com/avatar.png',
      phone: '18053376318',
    })

    expect(global.getMockStorage('pending_user_info_prompt')).toBeUndefined()
  })

  it('consumes the pending prompt before showing it once', () => {
    global.setMockStorage('pending_user_info_prompt', true)

    const shouldShow = authService.consumePendingUserInfoPrompt({
      id: 'user-1',
      nickname: '微信用户',
      avatar: '',
      phone: '',
    })

    expect(shouldShow).toBe(true)
    expect(global.getMockStorage('pending_user_info_prompt')).toBeUndefined()
  })

  it('respects the 24 hour skip window when marking prompt state', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-05-31T10:00:00.000Z'))
    global.setMockStorage('user_info_modal_skip_time', Date.now())

    authService.markPendingUserInfoPrompt({
      id: 'user-1',
      nickname: '微信用户',
      avatar: '',
      phone: '',
    })

    expect(global.getMockStorage('pending_user_info_prompt')).toBeUndefined()
  })
})
