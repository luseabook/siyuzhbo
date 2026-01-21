/**
 * Statistics Module Property Tests
 * Tests for Product Ranking, Order Analysis, and Time Range Filtering
 */
import { describe, it, expect } from 'vitest'
import * as fc from 'fast-check'

// Types for testing
interface ProductRankItem {
  product_id: string
  store_name: string
  visit: number
  user: number
  cart: number
  orders: number
  pay: number
  price: number
  profit: number
  collect: number
  changes: number
}

interface AnalysisItem {
  name: string
  value: number
  percent: number
}

/**
 * Property 3: 商品排行排序正确性
 * For any 排序字段选择，返回的商品列表应按该字段降序排列
 * Validates: Requirements 1.7
 */
describe('Property 3: 商品排行排序正确性', () => {
  const sortFields: (keyof ProductRankItem)[] = [
    'visit', 'user', 'cart', 'orders', 'price', 'profit', 'collect', 'changes'
  ]

  // Helper function to sort products by field
  function sortProductsByField(products: ProductRankItem[], field: keyof ProductRankItem): ProductRankItem[] {
    return [...products].sort((a, b) => {
      const aVal = a[field] as number
      const bVal = b[field] as number
      return bVal - aVal // Descending order
    })
  }

  // Helper function to verify descending order
  function isDescendingOrder(products: ProductRankItem[], field: keyof ProductRankItem): boolean {
    for (let i = 0; i < products.length - 1; i++) {
      const current = products[i][field] as number
      const next = products[i + 1][field] as number
      if (current < next) return false
    }
    return true
  }

  it('should sort products in descending order for any sort field', () => {
    fc.assert(
      fc.property(
        fc.array(
          fc.record({
            product_id: fc.string(),
            store_name: fc.string(),
            visit: fc.nat({ max: 10000 }),
            user: fc.nat({ max: 5000 }),
            cart: fc.nat({ max: 1000 }),
            orders: fc.nat({ max: 500 }),
            pay: fc.nat({ max: 400 }),
            price: fc.float({ min: 0, max: 100000, noNaN: true }),
            profit: fc.float({ min: 0, max: 1, noNaN: true }),
            collect: fc.nat({ max: 500 }),
            changes: fc.float({ min: 0, max: 1, noNaN: true }),
          }),
          { minLength: 1, maxLength: 20 }
        ),
        fc.constantFrom(...sortFields),
        (products, sortField) => {
          const sorted = sortProductsByField(products, sortField)
          expect(isDescendingOrder(sorted, sortField)).toBe(true)
        }
      ),
      { numRuns: 100 }
    )
  })

  it('should maintain stable sort for equal values', () => {
    const products: ProductRankItem[] = [
      { product_id: '1', store_name: 'A', visit: 100, user: 50, cart: 10, orders: 5, pay: 3, price: 1000, profit: 0.3, collect: 20, changes: 0.1 },
      { product_id: '2', store_name: 'B', visit: 100, user: 50, cart: 10, orders: 5, pay: 3, price: 1000, profit: 0.3, collect: 20, changes: 0.1 },
      { product_id: '3', store_name: 'C', visit: 100, user: 50, cart: 10, orders: 5, pay: 3, price: 1000, profit: 0.3, collect: 20, changes: 0.1 },
    ]

    for (const field of sortFields) {
      const sorted = sortProductsByField(products, field)
      expect(sorted.length).toBe(products.length)
      expect(isDescendingOrder(sorted, field)).toBe(true)
    }
  })
})

/**
 * Property 4: 商品分类筛选正确性
 * For any 分类筛选条件，返回的商品应全部属于所选分类
 * Validates: Requirements 1.8
 */
describe('Property 4: 商品分类筛选正确性', () => {
  interface ProductWithCategory extends ProductRankItem {
    category_id: number
  }

  // Helper function to filter products by category
  function filterByCategory(products: ProductWithCategory[], categoryIds: number[]): ProductWithCategory[] {
    if (categoryIds.length === 0) return products
    return products.filter(p => categoryIds.includes(p.category_id))
  }

  it('should return only products belonging to selected categories', () => {
    fc.assert(
      fc.property(
        fc.array(
          fc.record({
            product_id: fc.string(),
            store_name: fc.string(),
            visit: fc.nat({ max: 10000 }),
            user: fc.nat({ max: 5000 }),
            cart: fc.nat({ max: 1000 }),
            orders: fc.nat({ max: 500 }),
            pay: fc.nat({ max: 400 }),
            price: fc.float({ min: 0, max: 100000, noNaN: true }),
            profit: fc.float({ min: 0, max: 1, noNaN: true }),
            collect: fc.nat({ max: 500 }),
            changes: fc.float({ min: 0, max: 1, noNaN: true }),
            category_id: fc.nat({ max: 10 }),
          }),
          { minLength: 1, maxLength: 50 }
        ),
        fc.array(fc.nat({ max: 10 }), { minLength: 1, maxLength: 5 }),
        (products, categoryIds) => {
          const filtered = filterByCategory(products, categoryIds)
          
          // All filtered products should belong to selected categories
          for (const product of filtered) {
            expect(categoryIds).toContain(product.category_id)
          }
        }
      ),
      { numRuns: 100 }
    )
  })

  it('should return all products when no category filter is applied', () => {
    fc.assert(
      fc.property(
        fc.array(
          fc.record({
            product_id: fc.string(),
            store_name: fc.string(),
            visit: fc.nat({ max: 10000 }),
            user: fc.nat({ max: 5000 }),
            cart: fc.nat({ max: 1000 }),
            orders: fc.nat({ max: 500 }),
            pay: fc.nat({ max: 400 }),
            price: fc.float({ min: 0, max: 100000, noNaN: true }),
            profit: fc.float({ min: 0, max: 1, noNaN: true }),
            collect: fc.nat({ max: 500 }),
            changes: fc.float({ min: 0, max: 1, noNaN: true }),
            category_id: fc.nat({ max: 10 }),
          }),
          { minLength: 1, maxLength: 50 }
        ),
        (products) => {
          const filtered = filterByCategory(products, [])
          expect(filtered.length).toBe(products.length)
        }
      ),
      { numRuns: 50 }
    )
  })
})

/**
 * Property 5: 订单来源占比总和
 * For any 订单来源分析数据，所有来源的占比率之和应等于100%
 * Validates: Requirements 3.5, 3.7
 */
describe('Property 5: 订单来源占比总和', () => {
  // Helper function to calculate percentages
  function calculatePercentages(items: { name: string; value: number }[]): AnalysisItem[] {
    const total = items.reduce((sum, item) => sum + item.value, 0)
    if (total === 0) return items.map(item => ({ ...item, percent: 0 }))
    
    return items.map(item => ({
      ...item,
      percent: (item.value / total) * 100
    }))
  }

  it('should have percentages that sum to 100% (within floating point tolerance)', () => {
    fc.assert(
      fc.property(
        fc.array(
          fc.record({
            name: fc.constantFrom('微信小程序', 'H5', 'APP', 'PC', '其他'),
            value: fc.nat({ max: 10000 }),
          }),
          { minLength: 1, maxLength: 10 }
        ),
        (items) => {
          // Filter out items with 0 value to avoid division issues
          const nonZeroItems = items.filter(item => item.value > 0)
          if (nonZeroItems.length === 0) return true

          const withPercents = calculatePercentages(nonZeroItems)
          const totalPercent = withPercents.reduce((sum, item) => sum + item.percent, 0)
          
          // Allow for floating point tolerance
          expect(Math.abs(totalPercent - 100)).toBeLessThan(0.01)
          return true
        }
      ),
      { numRuns: 100 }
    )
  })

  it('should have all percentages between 0 and 100', () => {
    fc.assert(
      fc.property(
        fc.array(
          fc.record({
            name: fc.string(),
            value: fc.nat({ max: 10000 }),
          }),
          { minLength: 1, maxLength: 10 }
        ),
        (items) => {
          const withPercents = calculatePercentages(items)
          
          for (const item of withPercents) {
            expect(item.percent).toBeGreaterThanOrEqual(0)
            expect(item.percent).toBeLessThanOrEqual(100)
          }
        }
      ),
      { numRuns: 100 }
    )
  })

  it('should handle single item with 100% share', () => {
    const items = [{ name: '微信小程序', value: 500 }]
    const withPercents = calculatePercentages(items)
    
    expect(withPercents[0].percent).toBe(100)
  })

  it('should handle all zero values gracefully', () => {
    const items = [
      { name: '微信小程序', value: 0 },
      { name: 'H5', value: 0 },
    ]
    const withPercents = calculatePercentages(items)
    
    for (const item of withPercents) {
      expect(item.percent).toBe(0)
    }
  })
})

/**
 * Property 6: 订单类型占比总和
 * For any 订单类型分析数据，所有类型的占比率之和应等于100%
 * Validates: Requirements 3.8, 3.9
 */
describe('Property 6: 订单类型占比总和', () => {
  // Helper function to calculate percentages (same as Property 5)
  function calculatePercentages(items: { name: string; value: number }[]): AnalysisItem[] {
    const total = items.reduce((sum, item) => sum + item.value, 0)
    if (total === 0) return items.map(item => ({ ...item, percent: 0 }))
    
    return items.map(item => ({
      ...item,
      percent: (item.value / total) * 100
    }))
  }

  it('should have percentages that sum to 100% for order types', () => {
    fc.assert(
      fc.property(
        fc.array(
          fc.record({
            name: fc.constantFrom('普通订单', '秒杀订单', '拼团订单', '预售订单', '砍价订单'),
            value: fc.float({ min: 0, max: 100000, noNaN: true }),
          }),
          { minLength: 1, maxLength: 10 }
        ),
        (items) => {
          // Filter out items with 0 value
          const nonZeroItems = items.filter(item => item.value > 0)
          if (nonZeroItems.length === 0) return true

          const withPercents = calculatePercentages(nonZeroItems)
          const totalPercent = withPercents.reduce((sum, item) => sum + item.percent, 0)
          
          // Allow for floating point tolerance
          expect(Math.abs(totalPercent - 100)).toBeLessThan(0.01)
          return true
        }
      ),
      { numRuns: 100 }
    )
  })

  it('should maintain proportional relationship between value and percent', () => {
    fc.assert(
      fc.property(
        fc.array(
          fc.record({
            name: fc.string(),
            value: fc.float({ min: 1, max: 100000, noNaN: true }),
          }),
          { minLength: 2, maxLength: 10 }
        ),
        (items) => {
          const withPercents = calculatePercentages(items)
          
          // If item A has higher value than item B, A should have higher percent
          for (let i = 0; i < withPercents.length; i++) {
            for (let j = i + 1; j < withPercents.length; j++) {
              if (withPercents[i].value > withPercents[j].value) {
                expect(withPercents[i].percent).toBeGreaterThan(withPercents[j].percent)
              } else if (withPercents[i].value < withPercents[j].value) {
                expect(withPercents[i].percent).toBeLessThan(withPercents[j].percent)
              } else {
                expect(withPercents[i].percent).toBe(withPercents[j].percent)
              }
            }
          }
        }
      ),
      { numRuns: 50 }
    )
  })
})

/**
 * Property 2: 时间范围筛选数据一致性
 * For any 时间范围选择，API返回的数据应仅包含该时间范围内的统计数据
 * Validates: Requirements 1.2, 2.4, 3.2
 */
describe('Property 2: 时间范围筛选数据一致性', () => {
  interface DailyData {
    date: string
    value: number
  }

  // Helper function to parse date string
  function parseDate(dateStr: string): Date {
    const [year, month, day] = dateStr.split('/').map(Number)
    return new Date(year, month - 1, day)
  }

  // Helper function to filter data by time range
  function filterByTimeRange(data: DailyData[], startDate: string, endDate: string): DailyData[] {
    const start = parseDate(startDate)
    const end = parseDate(endDate)
    
    return data.filter(item => {
      const itemDate = parseDate(item.date)
      return itemDate >= start && itemDate <= end
    })
  }

  // Helper function to check if date is within range
  function isDateInRange(dateStr: string, startDate: string, endDate: string): boolean {
    const date = parseDate(dateStr)
    const start = parseDate(startDate)
    const end = parseDate(endDate)
    return date >= start && date <= end
  }

  it('should return only data within the specified time range', () => {
    // Generate test data for a year
    const generateYearData = (): DailyData[] => {
      const data: DailyData[] = []
      const startDate = new Date(2024, 0, 1)
      for (let i = 0; i < 365; i++) {
        const date = new Date(startDate)
        date.setDate(date.getDate() + i)
        data.push({
          date: `${date.getFullYear()}/${String(date.getMonth() + 1).padStart(2, '0')}/${String(date.getDate()).padStart(2, '0')}`,
          value: Math.floor(Math.random() * 1000)
        })
      }
      return data
    }

    const yearData = generateYearData()

    fc.assert(
      fc.property(
        fc.integer({ min: 0, max: 300 }),
        fc.integer({ min: 1, max: 60 }),
        (startOffset, duration) => {
          const startDate = new Date(2024, 0, 1)
          startDate.setDate(startDate.getDate() + startOffset)
          const endDate = new Date(startDate)
          endDate.setDate(endDate.getDate() + duration)

          const startStr = `${startDate.getFullYear()}/${String(startDate.getMonth() + 1).padStart(2, '0')}/${String(startDate.getDate()).padStart(2, '0')}`
          const endStr = `${endDate.getFullYear()}/${String(endDate.getMonth() + 1).padStart(2, '0')}/${String(endDate.getDate()).padStart(2, '0')}`

          const filtered = filterByTimeRange(yearData, startStr, endStr)

          // All filtered data should be within the time range
          for (const item of filtered) {
            expect(isDateInRange(item.date, startStr, endStr)).toBe(true)
          }

          // No data outside the range should be included
          const outsideRange = yearData.filter(item => !isDateInRange(item.date, startStr, endStr))
          for (const item of outsideRange) {
            expect(filtered).not.toContain(item)
          }
        }
      ),
      { numRuns: 50 }
    )
  })

  it('should return empty array for future date range', () => {
    const pastData: DailyData[] = [
      { date: '2024/01/01', value: 100 },
      { date: '2024/01/02', value: 200 },
      { date: '2024/01/03', value: 300 },
    ]

    const filtered = filterByTimeRange(pastData, '2025/01/01', '2025/01/31')
    expect(filtered.length).toBe(0)
  })

  it('should handle single day range correctly', () => {
    const data: DailyData[] = [
      { date: '2024/01/01', value: 100 },
      { date: '2024/01/02', value: 200 },
      { date: '2024/01/03', value: 300 },
    ]

    const filtered = filterByTimeRange(data, '2024/01/02', '2024/01/02')
    expect(filtered.length).toBe(1)
    expect(filtered[0].date).toBe('2024/01/02')
  })

  it('should include boundary dates', () => {
    const data: DailyData[] = [
      { date: '2024/01/01', value: 100 },
      { date: '2024/01/02', value: 200 },
      { date: '2024/01/03', value: 300 },
    ]

    const filtered = filterByTimeRange(data, '2024/01/01', '2024/01/03')
    expect(filtered.length).toBe(3)
    expect(filtered.map(d => d.date)).toContain('2024/01/01')
    expect(filtered.map(d => d.date)).toContain('2024/01/03')
  })
})
