// tests/utils/performance.test.js
// 性能优化工具测试
// **Validates: Requirements 27.1, 27.2, 27.3, 27.4, 27.5**

import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

// Mock wx API
global.wx = {
  getStorageSync: vi.fn(),
  setStorageSync: vi.fn(),
  removeStorageSync: vi.fn(),
  navigateTo: vi.fn()
}

// Import after mocking
const {
  SetDataOptimizer,
  createSetDataOptimizer,
  diffData,
  diffList,
  imageOptimizer,
  PreloadManager,
  performanceMonitor
} = require('../../utils/performance')

describe('SetDataOptimizer', () => {
  let mockContext
  let optimizer

  beforeEach(() => {
    vi.useFakeTimers()
    mockContext = {
      setData: vi.fn()
    }
    optimizer = new SetDataOptimizer(mockContext, { delay: 16, maxDelay: 100 })
  })

  afterEach(() => {
    optimizer.destroy()
    vi.useRealTimers()
  })

  it('should batch multiple setData calls', () => {
    optimizer.set({ a: 1 })
    optimizer.set({ b: 2 })
    optimizer.set({ c: 3 })

    // setData should not be called yet
    expect(mockContext.setData).not.toHaveBeenCalled()

    // Advance timer
    vi.advanceTimersByTime(20)

    // setData should be called once with merged data
    expect(mockContext.setData).toHaveBeenCalledTimes(1)
    expect(mockContext.setData).toHaveBeenCalledWith(
      { a: 1, b: 2, c: 3 },
      undefined
    )
  })

  it('should flush immediately when maxDelay is reached', () => {
    optimizer.set({ a: 1 })
    
    // Advance time but not enough to trigger
    vi.advanceTimersByTime(50)
    optimizer.set({ b: 2 })
    
    vi.advanceTimersByTime(50)
    optimizer.set({ c: 3 })
    
    // Should have flushed due to maxDelay
    expect(mockContext.setData).toHaveBeenCalled()
  })

  it('should call flush immediately', () => {
    optimizer.set({ a: 1 })
    optimizer.flush()

    expect(mockContext.setData).toHaveBeenCalledWith({ a: 1 }, undefined)
  })

  it('should clear pending data on destroy', () => {
    optimizer.set({ a: 1 })
    optimizer.destroy()

    vi.advanceTimersByTime(100)
    expect(mockContext.setData).not.toHaveBeenCalled()
  })
})

describe('diffData', () => {
  it('should return empty object for identical data', () => {
    const oldData = { a: 1, b: 2 }
    const newData = { a: 1, b: 2 }
    
    const diff = diffData(oldData, newData)
    expect(diff).toEqual({})
  })

  it('should detect changed values', () => {
    const oldData = { a: 1, b: 2 }
    const newData = { a: 1, b: 3 }
    
    const diff = diffData(oldData, newData)
    expect(diff).toEqual({ b: 3 })
  })

  it('should detect new values', () => {
    const oldData = { a: 1 }
    const newData = { a: 1, b: 2 }
    
    const diff = diffData(oldData, newData)
    expect(diff).toEqual({ b: 2 })
  })

  it('should handle nested objects', () => {
    const oldData = { user: { name: 'John', age: 20 } }
    const newData = { user: { name: 'John', age: 21 } }
    
    const diff = diffData(oldData, newData)
    expect(diff).toEqual({ 'user.age': 21 })
  })

  it('should handle arrays', () => {
    const oldData = { items: [1, 2, 3] }
    const newData = { items: [1, 2, 4] }
    
    const diff = diffData(oldData, newData)
    expect(diff).toEqual({ items: [1, 2, 4] })
  })

  it('should handle null values', () => {
    const oldData = { a: 1 }
    const newData = { a: null }
    
    const diff = diffData(oldData, newData)
    expect(diff).toEqual({ a: null })
  })

  it('should use prefix for nested paths', () => {
    const oldData = { name: 'John' }
    const newData = { name: 'Jane' }
    
    const diff = diffData(oldData, newData, 'user')
    expect(diff).toEqual({ 'user.name': 'Jane' })
  })
})

describe('diffList', () => {
  it('should return full list when old list is empty', () => {
    const oldList = []
    const newList = [{ id: 1, name: 'A' }]
    
    const diff = diffList('items', oldList, newList)
    expect(diff).toEqual({ items: newList })
  })

  it('should detect changed items', () => {
    const oldList = [{ id: 1, name: 'A' }, { id: 2, name: 'B' }]
    const newList = [{ id: 1, name: 'A' }, { id: 2, name: 'C' }]
    
    const diff = diffList('items', oldList, newList)
    expect(diff['items[1]']).toEqual({ id: 2, name: 'C' })
  })

  it('should handle length changes', () => {
    const oldList = [{ id: 1 }, { id: 2 }]
    const newList = [{ id: 1 }]
    
    const diff = diffList('items', oldList, newList)
    expect(diff['items.length']).toBe(1)
  })
})

describe('imageOptimizer', () => {
  it('should return empty string for empty url', () => {
    expect(imageOptimizer.getOptimizedUrl('')).toBe('')
    expect(imageOptimizer.getOptimizedUrl(null)).toBe('')
  })

  it('should not modify non-OSS urls', () => {
    const url = 'https://example.com/image.jpg'
    expect(imageOptimizer.getOptimizedUrl(url)).toBe(url)
  })

  it('should add OSS processing params for OSS urls', () => {
    const url = 'https://bucket.oss-cn-hangzhou.aliyuncs.com/image.jpg'
    const optimized = imageOptimizer.getOptimizedUrl(url, {
      width: 200,
      height: 200,
      quality: 80
    })
    
    expect(optimized).toContain('x-oss-process=')
    expect(optimized).toContain('resize')
    expect(optimized).toContain('quality')
  })

  it('should not add params if already present', () => {
    const url = 'https://bucket.aliyuncs.com/image.jpg?x-oss-process=image/resize'
    expect(imageOptimizer.getOptimizedUrl(url)).toBe(url)
  })

  it('should generate thumbnail url', () => {
    const url = 'https://bucket.aliyuncs.com/image.jpg'
    const thumbnail = imageOptimizer.getThumbnail(url, 100)
    
    expect(thumbnail).toContain('x-oss-process=')
  })

  it('should generate list image url', () => {
    const url = 'https://bucket.aliyuncs.com/image.jpg'
    const listImage = imageOptimizer.getListImage(url)
    
    expect(listImage).toContain('x-oss-process=')
  })
})

describe('PreloadManager', () => {
  let manager

  beforeEach(() => {
    manager = new PreloadManager()
  })

  afterEach(() => {
    manager.clear()
  })

  it('should cache data with TTL', () => {
    manager.set('key1', { data: 'test' }, 5000)
    
    const cached = manager.get('key1')
    expect(cached).toEqual({ data: 'test' })
  })

  it('should return null for expired cache', () => {
    vi.useFakeTimers()
    
    manager.set('key1', { data: 'test' }, 1000)
    
    vi.advanceTimersByTime(2000)
    
    const cached = manager.get('key1')
    expect(cached).toBeNull()
    
    vi.useRealTimers()
  })

  it('should preload data', async () => {
    const fetcher = vi.fn().mockResolvedValue({ data: 'fetched' })
    
    const result = await manager.preload('key1', fetcher)
    
    expect(result).toEqual({ data: 'fetched' })
    expect(fetcher).toHaveBeenCalledTimes(1)
    
    // Second call should use cache
    const cached = await manager.preload('key1', fetcher)
    expect(cached).toEqual({ data: 'fetched' })
    expect(fetcher).toHaveBeenCalledTimes(1)
  })

  it('should force refresh when specified', async () => {
    const fetcher = vi.fn().mockResolvedValue({ data: 'new' })
    
    manager.set('key1', { data: 'old' })
    
    const result = await manager.preload('key1', fetcher, { force: true })
    
    expect(result).toEqual({ data: 'new' })
    expect(fetcher).toHaveBeenCalled()
  })

  it('should delete cache entry', () => {
    manager.set('key1', { data: 'test' })
    manager.delete('key1')
    
    expect(manager.get('key1')).toBeNull()
  })

  it('should clear all cache', () => {
    manager.set('key1', { data: 'test1' })
    manager.set('key2', { data: 'test2' })
    manager.clear()
    
    expect(manager.get('key1')).toBeNull()
    expect(manager.get('key2')).toBeNull()
  })
})

describe('performanceMonitor', () => {
  beforeEach(() => {
    performanceMonitor.clear()
  })

  it('should mark time points', () => {
    performanceMonitor.mark('start')
    
    expect(performanceMonitor.marks.has('start')).toBe(true)
  })

  it('should measure duration between marks', () => {
    vi.useFakeTimers()
    
    performanceMonitor.mark('start')
    vi.advanceTimersByTime(100)
    performanceMonitor.mark('end')
    
    const duration = performanceMonitor.measure('test', 'start', 'end')
    
    expect(duration).toBe(100)
    
    vi.useRealTimers()
  })

  it('should measure from mark to now', () => {
    vi.useFakeTimers()
    
    performanceMonitor.mark('start')
    vi.advanceTimersByTime(50)
    
    const duration = performanceMonitor.measure('test', 'start')
    
    expect(duration).toBe(50)
    
    vi.useRealTimers()
  })

  it('should return -1 for missing start mark', () => {
    const duration = performanceMonitor.measure('test', 'nonexistent')
    expect(duration).toBe(-1)
  })

  it('should generate performance report', () => {
    vi.useFakeTimers()
    
    performanceMonitor.mark('start')
    vi.advanceTimersByTime(100)
    performanceMonitor.measure('test1', 'start')
    
    performanceMonitor.mark('start2')
    vi.advanceTimersByTime(200)
    performanceMonitor.measure('test1', 'start2')
    
    const report = performanceMonitor.getReport()
    
    expect(report.summary.test1).toBeDefined()
    expect(report.summary.test1.count).toBe(2)
    expect(report.summary.test1.avg).toBe(150)
    
    vi.useRealTimers()
  })
})
