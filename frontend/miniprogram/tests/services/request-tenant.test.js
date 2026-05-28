import { afterEach, beforeEach, describe, expect, it } from 'vitest'

const apiConfig = require('../../config/api')
const { get, setToken, upload } = require('../../services/request')

describe('Request Service - Tenant Header', () => {
  let originalWxRequest
  let originalWxUploadFile
  let capturedOptions

  beforeEach(() => {
    global.resetMockStorage()
    capturedOptions = null
    apiConfig.tenantID = ''

    originalWxRequest = global.wx.request
    originalWxUploadFile = global.wx.uploadFile
    global.wx.request = (options) => {
      capturedOptions = options
      if (options.success) {
        options.success({ statusCode: 200, data: { code: 0, data: {} } })
      }
    }
  })

  afterEach(() => {
    apiConfig.tenantID = ''
    global.wx.request = originalWxRequest
    global.wx.uploadFile = originalWxUploadFile
  })

  it('sends configured tenant id through the X-Tenant-ID header', async () => {
    apiConfig.tenantID = 'tenant_demo'

    await get('/public/diy/home', {}, { showError: false })

    expect(capturedOptions).toBeTruthy()
    expect(capturedOptions.header['X-Tenant-ID']).toBe('tenant_demo')
  })

  it('prefers tenant id from storage over static config', async () => {
    apiConfig.tenantID = 'tenant_demo'
    global.setMockStorage('tenant_id', 'tenant_runtime')

    await get('/public/shop/config', {}, { showError: false })

    expect(capturedOptions).toBeTruthy()
    expect(capturedOptions.header['X-Tenant-ID']).toBe('tenant_runtime')
  })

  it('keeps the tenant header when refreshing the token after a 401', async () => {
    apiConfig.tenantID = 'tenant_demo'
    setToken('stale-token')

    const requestCalls = []
    global.wx.request = (options) => {
      requestCalls.push(options)

      if (requestCalls.length === 1) {
        options.success?.({ statusCode: 401, data: { message: 'expired' } })
        return
      }

      if (requestCalls.length === 2) {
        options.success?.({ statusCode: 200, data: { data: { token: 'fresh-token' } } })
        return
      }

      options.success?.({ statusCode: 200, data: { code: 0, data: { ok: true } } })
    }

    await get('/member/orders', {}, { showError: false })

    expect(requestCalls[1].url).toContain('/auth/wx-login')
    expect(requestCalls[1].header['X-Tenant-ID']).toBe('tenant_demo')
    expect(requestCalls[2].header['X-Tenant-ID']).toBe('tenant_demo')
  })

  it('sends the tenant header for file uploads too', async () => {
    apiConfig.tenantID = 'tenant_demo'
    setToken('upload-token')

    let uploadOptions = null
    global.wx.uploadFile = (options) => {
      uploadOptions = options
      options.success?.({ statusCode: 200, data: '{"code":0,"data":{"url":"https://example.com/file.jpg"}}' })
    }

    await upload('/upload/image', '/tmp/avatar.png', 'file', {}, { showLoading: false })

    expect(uploadOptions).toBeTruthy()
    expect(uploadOptions.header['X-Tenant-ID']).toBe('tenant_demo')
    expect(uploadOptions.header.Authorization).toBe('Bearer upload-token')
  })
})
