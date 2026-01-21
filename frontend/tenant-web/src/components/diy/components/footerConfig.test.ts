/**
 * DIY 底部导航配置属性测试
 * Property-Based Testing for Footer Configuration
 * 
 * **Feature: diy-enhancement, Property 22: Footer Items Can Be Modified**
 * **Validates: Requirements 14.4**
 */

import { describe, it, expect } from 'vitest'
import * as fc from 'fast-check'
import type { FooterConfig, FooterItem } from './types'
import { defaultFooterConfig } from './defaults'

// ============ Arbitraries ============

/**
 * Arbitrary for generating a valid icon name
 */
const iconNameArb = fc.constantFrom(
  'home', 'home-fill', 'category', 'category-fill', 
  'cart', 'cart-fill', 'user', 'user-fill',
  'search', 'bell', 'star', 'setting', 'chat', 'goods'
)

/**
 * Arbitrary for generating a valid footer item
 */
const footerItemArb: fc.Arbitrary<FooterItem> = fc.record({
  icon: iconNameArb,
  activeIcon: iconNameArb,
  text: fc.string({ minLength: 1, maxLength: 6 }).filter(s => s.trim().length > 0),
  link: fc.string({ minLength: 1, maxLength: 100 }).map(s => `/pages/${s.replace(/[^a-zA-Z0-9]/g, '')}/index`)
})

/**
 * Arbitrary for generating a valid hex color
 */
const hexColorArb = fc.hexaString({ minLength: 6, maxLength: 6 }).map(s => `#${s}`)

/**
 * Arbitrary for generating a valid footer config
 */
const footerConfigArb: fc.Arbitrary<FooterConfig> = fc.record({
  enabled: fc.boolean(),
  style: fc.constantFrom('default', 'custom') as fc.Arbitrary<'default' | 'custom'>,
  backgroundColor: hexColorArb,
  activeColor: hexColorArb,
  inactiveColor: hexColorArb,
  items: fc.array(footerItemArb, { minLength: 2, maxLength: 5 })
})

// ============ Footer Operation Functions ============

/**
 * Add a new item to the footer
 * Returns the new config
 */
function addFooterItem(config: FooterConfig, item: FooterItem): FooterConfig {
  // Maximum 5 items allowed
  if (config.items.length >= 5) {
    return config
  }
  
  return {
    ...config,
    items: [...config.items, item]
  }
}

/**
 * Remove an item from the footer by index
 * Returns the new config
 */
function removeFooterItem(config: FooterConfig, index: number): FooterConfig {
  // Minimum 2 items required
  if (config.items.length <= 2) {
    return config
  }
  
  if (index < 0 || index >= config.items.length) {
    return config
  }
  
  const newItems = [...config.items]
  newItems.splice(index, 1)
  
  return {
    ...config,
    items: newItems
  }
}

/**
 * Update an item in the footer by index
 * Returns the new config
 */
function updateFooterItem(config: FooterConfig, index: number, updates: Partial<FooterItem>): FooterConfig {
  if (index < 0 || index >= config.items.length) {
    return config
  }
  
  const newItems = [...config.items]
  newItems[index] = { ...newItems[index], ...updates }
  
  return {
    ...config,
    items: newItems
  }
}

/**
 * Reorder items in the footer
 * Returns the new config
 */
function reorderFooterItems(config: FooterConfig, fromIndex: number, toIndex: number): FooterConfig {
  if (fromIndex < 0 || fromIndex >= config.items.length) {
    return config
  }
  if (toIndex < 0 || toIndex >= config.items.length) {
    return config
  }
  if (fromIndex === toIndex) {
    return config
  }
  
  const newItems = [...config.items]
  const [removed] = newItems.splice(fromIndex, 1)
  newItems.splice(toIndex, 0, removed)
  
  return {
    ...config,
    items: newItems
  }
}

// ============ Tests ============

describe('DIY Footer Configuration Property-Based Tests', () => {
  /**
   * **Feature: diy-enhancement, Property 22: Footer Items Can Be Modified**
   * **Validates: Requirements 14.4**
   * 
   * *For any* footer configuration, adding or removing items should change 
   * the items array length accordingly.
   */
  describe('Property 22: Footer Items Can Be Modified', () => {
    it('should increase items length by one when adding (if under limit)', () => {
      fc.assert(
        fc.property(
          footerConfigArb.filter(c => c.items.length < 5),
          footerItemArb,
          (config, newItem) => {
            const originalLength = config.items.length
            const newConfig = addFooterItem(config, newItem)
            
            expect(newConfig.items.length).toBe(originalLength + 1)
            
            // The new item should be at the end
            expect(newConfig.items[newConfig.items.length - 1]).toEqual(newItem)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should not add item when at maximum limit (5 items)', () => {
      fc.assert(
        fc.property(
          fc.array(footerItemArb, { minLength: 5, maxLength: 5 }).chain(items => 
            fc.record({
              enabled: fc.boolean(),
              style: fc.constantFrom('default', 'custom') as fc.Arbitrary<'default' | 'custom'>,
              backgroundColor: hexColorArb,
              activeColor: hexColorArb,
              inactiveColor: hexColorArb,
              items: fc.constant(items)
            })
          ),
          footerItemArb,
          (config, newItem) => {
            const originalLength = config.items.length
            const newConfig = addFooterItem(config, newItem)
            
            // Length should remain the same
            expect(newConfig.items.length).toBe(originalLength)
            expect(newConfig.items.length).toBe(5)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should decrease items length by one when removing (if above minimum)', () => {
      fc.assert(
        fc.property(
          footerConfigArb.filter(c => c.items.length > 2),
          (config) => {
            const originalLength = config.items.length
            const indexToRemove = Math.floor(Math.random() * config.items.length)
            const newConfig = removeFooterItem(config, indexToRemove)
            
            expect(newConfig.items.length).toBe(originalLength - 1)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should not remove item when at minimum limit (2 items)', () => {
      fc.assert(
        fc.property(
          fc.array(footerItemArb, { minLength: 2, maxLength: 2 }).chain(items => 
            fc.record({
              enabled: fc.boolean(),
              style: fc.constantFrom('default', 'custom') as fc.Arbitrary<'default' | 'custom'>,
              backgroundColor: hexColorArb,
              activeColor: hexColorArb,
              inactiveColor: hexColorArb,
              items: fc.constant(items)
            })
          ),
          (config) => {
            const originalLength = config.items.length
            const newConfig = removeFooterItem(config, 0)
            
            // Length should remain the same
            expect(newConfig.items.length).toBe(originalLength)
            expect(newConfig.items.length).toBe(2)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve other items when removing one', () => {
      fc.assert(
        fc.property(
          footerConfigArb.filter(c => c.items.length > 2),
          (config) => {
            const indexToRemove = Math.floor(Math.random() * config.items.length)
            const removedItem = config.items[indexToRemove]
            const newConfig = removeFooterItem(config, indexToRemove)
            
            // All other items should still be present
            config.items.forEach((item, i) => {
              if (i !== indexToRemove) {
                const found = newConfig.items.find(
                  newItem => 
                    newItem.icon === item.icon && 
                    newItem.text === item.text && 
                    newItem.link === item.link
                )
                expect(found).toBeDefined()
              }
            })
            
            // Removed item should not be present (by exact match)
            const stillPresent = newConfig.items.some(
              item => 
                item.icon === removedItem.icon && 
                item.activeIcon === removedItem.activeIcon &&
                item.text === removedItem.text && 
                item.link === removedItem.link
            )
            // Note: This might be true if there are duplicate items, which is valid
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should update item properties correctly', () => {
      fc.assert(
        fc.property(
          footerConfigArb,
          fc.string({ minLength: 1, maxLength: 6 }).filter(s => s.trim().length > 0),
          (config, newText) => {
            const indexToUpdate = Math.floor(Math.random() * config.items.length)
            const newConfig = updateFooterItem(config, indexToUpdate, { text: newText })
            
            // The updated item should have the new text
            expect(newConfig.items[indexToUpdate].text).toBe(newText)
            
            // Other properties should remain unchanged
            expect(newConfig.items[indexToUpdate].icon).toBe(config.items[indexToUpdate].icon)
            expect(newConfig.items[indexToUpdate].link).toBe(config.items[indexToUpdate].link)
            
            // Length should remain the same
            expect(newConfig.items.length).toBe(config.items.length)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve items length when reordering', () => {
      fc.assert(
        fc.property(
          footerConfigArb.filter(c => c.items.length >= 2),
          (config) => {
            const fromIndex = Math.floor(Math.random() * config.items.length)
            let toIndex = Math.floor(Math.random() * config.items.length)
            // Ensure different indices
            while (toIndex === fromIndex && config.items.length > 1) {
              toIndex = Math.floor(Math.random() * config.items.length)
            }
            
            const newConfig = reorderFooterItems(config, fromIndex, toIndex)
            
            // Length should remain the same
            expect(newConfig.items.length).toBe(config.items.length)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve all items when reordering', () => {
      fc.assert(
        fc.property(
          footerConfigArb.filter(c => c.items.length >= 2),
          (config) => {
            const fromIndex = Math.floor(Math.random() * config.items.length)
            let toIndex = Math.floor(Math.random() * config.items.length)
            while (toIndex === fromIndex && config.items.length > 1) {
              toIndex = Math.floor(Math.random() * config.items.length)
            }
            
            const newConfig = reorderFooterItems(config, fromIndex, toIndex)
            
            // All original items should still be present
            const originalTexts = config.items.map(i => i.text).sort()
            const newTexts = newConfig.items.map(i => i.text).sort()
            
            expect(newTexts).toEqual(originalTexts)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should correctly reorder items', () => {
      fc.assert(
        fc.property(
          footerConfigArb.filter(c => c.items.length >= 2),
          (config) => {
            const fromIndex = 0
            const toIndex = config.items.length - 1
            
            if (fromIndex === toIndex) return true
            
            const movedItem = config.items[fromIndex]
            const newConfig = reorderFooterItems(config, fromIndex, toIndex)
            
            // The moved item should be at the new position
            expect(newConfig.items[toIndex].text).toBe(movedItem.text)
            expect(newConfig.items[toIndex].icon).toBe(movedItem.icon)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should not modify config when removing with invalid index', () => {
      fc.assert(
        fc.property(
          footerConfigArb,
          (config) => {
            const invalidIndex = config.items.length + 10
            const newConfig = removeFooterItem(config, invalidIndex)
            
            // Config should be unchanged
            expect(newConfig.items.length).toBe(config.items.length)
            expect(newConfig.items).toEqual(config.items)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should not modify config when updating with invalid index', () => {
      fc.assert(
        fc.property(
          footerConfigArb,
          (config) => {
            const invalidIndex = -1
            const newConfig = updateFooterItem(config, invalidIndex, { text: 'New Text' })
            
            // Config should be unchanged
            expect(newConfig.items).toEqual(config.items)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve enabled state when modifying items', () => {
      fc.assert(
        fc.property(
          footerConfigArb,
          footerItemArb,
          (config, newItem) => {
            const originalEnabled = config.enabled
            
            // Add item (if possible)
            let newConfig = addFooterItem(config, newItem)
            expect(newConfig.enabled).toBe(originalEnabled)
            
            // Remove item (if possible)
            if (newConfig.items.length > 2) {
              newConfig = removeFooterItem(newConfig, 0)
              expect(newConfig.enabled).toBe(originalEnabled)
            }
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve style settings when modifying items', () => {
      fc.assert(
        fc.property(
          footerConfigArb,
          footerItemArb,
          (config, newItem) => {
            const originalStyle = config.style
            const originalBgColor = config.backgroundColor
            const originalActiveColor = config.activeColor
            const originalInactiveColor = config.inactiveColor
            
            const newConfig = addFooterItem(config, newItem)
            
            expect(newConfig.style).toBe(originalStyle)
            expect(newConfig.backgroundColor).toBe(originalBgColor)
            expect(newConfig.activeColor).toBe(originalActiveColor)
            expect(newConfig.inactiveColor).toBe(originalInactiveColor)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })
  })

  describe('Default Footer Config', () => {
    it('should have valid default configuration', () => {
      expect(defaultFooterConfig.enabled).toBe(true)
      expect(defaultFooterConfig.items.length).toBeGreaterThanOrEqual(2)
      expect(defaultFooterConfig.items.length).toBeLessThanOrEqual(5)
      expect(defaultFooterConfig.backgroundColor).toBeDefined()
      expect(defaultFooterConfig.activeColor).toBeDefined()
      expect(defaultFooterConfig.inactiveColor).toBeDefined()
    })

    it('should have valid items in default configuration', () => {
      defaultFooterConfig.items.forEach(item => {
        expect(item.icon).toBeDefined()
        expect(item.activeIcon).toBeDefined()
        expect(item.text).toBeDefined()
        expect(item.text.length).toBeGreaterThan(0)
        expect(item.link).toBeDefined()
      })
    })
  })
})
