import assert from 'node:assert/strict'
import test from 'node:test'

import {
  type LiveRoomProductNavigationTarget,
  resolveLiveRoomProductNavigation,
} from './liveRoomProduct'

test('resolveLiveRoomProductNavigation returns detail route for internal products', () => {
  const result = resolveLiveRoomProductNavigation({
    id: 'rp-1',
    product_id: 'p-1',
    product_type: 'internal',
    product_name: '站内商品',
  })

  assert.deepEqual<LiveRoomProductNavigationTarget>(result, {
    kind: 'internal',
    url: '/pages/goods/detail?id=p-1',
  })
})

test('resolveLiveRoomProductNavigation returns external target for external products', () => {
  const result = resolveLiveRoomProductNavigation({
    id: 'rp-2',
    product_type: 'external',
    product_name: '外链商品',
    external_url: 'https://example.com/product?id=1',
  })

  assert.deepEqual<LiveRoomProductNavigationTarget>(result, {
    kind: 'external',
    url: 'https://example.com/product?id=1',
  })
})

test('resolveLiveRoomProductNavigation rejects invalid external urls', () => {
  const result = resolveLiveRoomProductNavigation({
    id: 'rp-3',
    product_type: 'external',
    product_name: '坏链接',
    external_url: 'javascript:alert(1)',
  })

  assert.equal(result, null)
})
