import { beforeEach, describe, expect, it, vi } from 'vitest'

const request = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn()
}))

vi.mock('../utils/request', () => request)

import {
  claimCoupon,
  getAvailableCoupons,
  getCouponsForOrder,
  getMyCoupons
} from './coupon'

describe('coupon api', () => {
  beforeEach(() => {
    request.get.mockReset()
    request.post.mockReset()
  })

  it('uses the user coupon routes exposed by the backend', async () => {
    request.get.mockResolvedValueOnce({ list: [], total: 0 })
    await getAvailableCoupons({ page: 2, page_size: 10 })
    expect(request.get).toHaveBeenCalledWith('/coupons/center', { page: 2, pageSize: 10 })

    request.post.mockResolvedValueOnce({
      id: 'uc_1',
      coupon_id: 'coupon_1',
      name: '新人券',
      type: 'fixed',
      amount: '10',
      minAmount: '100',
      startTime: '2026-01-01T00:00:00Z',
      endTime: '2026-12-31T23:59:59Z',
      status: 'unused',
      created_at: '2026-01-01T00:00:00Z'
    })
    await claimCoupon('coupon_1')
    expect(request.post).toHaveBeenCalledWith('/coupons/coupon_1/receive')

    request.get.mockResolvedValueOnce([])
    await getCouponsForOrder(88)
    expect(request.get).toHaveBeenCalledWith('/coupons/available', { amount: 88 })
  })

  it('normalizes backend coupon records to the H5 coupon card shape', async () => {
    request.get.mockResolvedValueOnce({
      list: [{
        id: 'uc_1',
        coupon_id: 'coupon_1',
        name: '新人券',
        type: 'fixed',
        amount: '10.5',
        minAmount: '99',
        startTime: '2026-01-01T00:00:00Z',
        endTime: '2026-12-31T23:59:59Z',
        status: 'unused',
        created_at: '2026-01-02T00:00:00Z'
      }],
      total: 1
    })

    const result = await getMyCoupons({ status: 'unused', page: 1, page_size: 20 })

    expect(request.get).toHaveBeenCalledWith('/coupons', { status: 'unused', page: 1, pageSize: 20 })
    expect(result.list[0]).toMatchObject({
      id: 'uc_1',
      coupon_id: 'coupon_1',
      coupon_name: '新人券',
      coupon_type: 'full_reduce',
      type_name: '满减券',
      coupon_value: 10.5,
      min_price: 99,
      use_start_time: '2026-01-01T00:00:00Z',
      use_end_time: '2026-12-31T23:59:59Z',
      status: 'unused',
      status_name: '未使用',
      received_at: '2026-01-02T00:00:00Z'
    })
  })
})
