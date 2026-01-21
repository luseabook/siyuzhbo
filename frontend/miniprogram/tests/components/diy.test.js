// tests/components/diy.test.js
// Property-based tests for DIY components
// **Feature: wechat-miniprogram-refactor, Property 11: DIY Component Rendering**
// **Validates: Requirements 3.2**

import { describe, it, expect, beforeEach } from 'vitest'
import * as fc from 'fast-check'

// Import DIY component utilities
const {
  DIY_COMPONENT_TYPES,
  DIY_COMPONENT_DEFAULTS,
  getComponentName,
  getDefaultConfig,
  mergeConfig,
  validateConfig
} = require('../../components/diy/index.js')

/**
 * Pure function that simulates DIY page rendering
 * Returns an array of rendered component info
 * @param {Object} diyConfig - DIY page configuration
 * @returns {Array} - Array of rendered component info
 */
function renderDiyPage(diyConfig) {
  if (!diyConfig || !diyConfig.components || !Array.isArray(diyConfig.components)) {
    return []
  }

  const renderedComponents = []

  for (let i = 0; i < diyConfig.components.length; i++) {
    const component = diyConfig.components[i]
    
    if (!component || !component.type) {
      continue
    }

    const componentName = getComponentName(component.type)
    
    if (!componentName) {
      // Unknown component type, skip
      continue
    }

    // Merge with defaults
    const mergedConfig = mergeConfig(component.type, component.config || {})
    
    // Validate config
    const isValid = validateConfig(component.type, mergedConfig)

    renderedComponents.push({
      index: i,
      type: component.type,
      componentName,
      config: mergedConfig,
      isValid,
      id: component.id || `component_${i}`
    })
  }

  return renderedComponents
}

/**
 * Check if components are rendered in correct order
 * @param {Array} components - Original components array
 * @param {Array} rendered - Rendered components array
 * @returns {boolean}
 */
function checkRenderOrder(components, rendered) {
  if (!components || components.length === 0) {
    return rendered.length === 0
  }

  // Filter out invalid components from original
  const validOriginal = components.filter(c => c && c.type && DIY_COMPONENT_TYPES[c.type])
  
  if (validOriginal.length !== rendered.length) {
    return false
  }

  // Check order is preserved
  for (let i = 0; i < rendered.length; i++) {
    const originalIndex = rendered[i].index
    // Verify the rendered component matches the original at that index
    if (components[originalIndex].type !== rendered[i].type) {
      return false
    }
  }

  return true
}

/**
 * Check if component has all required properties from config
 * @param {Object} rendered - Rendered component
 * @param {Object} originalConfig - Original config
 * @returns {boolean}
 */
function checkConfigProperties(rendered, originalConfig) {
  if (!originalConfig) return true
  
  // All original config properties should be present in merged config
  for (const key of Object.keys(originalConfig)) {
    if (rendered.config[key] !== originalConfig[key]) {
      // Check if it's a nested object/array
      if (typeof originalConfig[key] === 'object') {
        if (JSON.stringify(rendered.config[key]) !== JSON.stringify(originalConfig[key])) {
          return false
        }
      } else {
        return false
      }
    }
  }
  
  return true
}

// Arbitraries for DIY components

// Banner item arbitrary
const bannerItemArbitrary = fc.record({
  image: fc.webUrl(),
  url: fc.option(fc.webUrl(), { nil: undefined }),
  title: fc.option(fc.string({ minLength: 0, maxLength: 50 }), { nil: undefined })
})

// Banner config arbitrary
const bannerConfigArbitrary = fc.record({
  list: fc.array(bannerItemArbitrary, { minLength: 1, maxLength: 10 }),
  showDots: fc.boolean(),
  autoplay: fc.boolean(),
  interval: fc.integer({ min: 1000, max: 10000 }),
  circular: fc.boolean(),
  height: fc.integer({ min: 100, max: 600 })
})

// Product arbitrary
const productArbitrary = fc.record({
  id: fc.uuid(),
  name: fc.string({ minLength: 1, maxLength: 100 }),
  image: fc.webUrl(),
  price: fc.integer({ min: 1, max: 9999900 }).map(n => n / 100), // Price in cents converted to dollars
  original_price: fc.option(fc.integer({ min: 1, max: 9999900 }).map(n => n / 100), { nil: undefined }),
  sales: fc.integer({ min: 0, max: 100000 }),
  stock: fc.integer({ min: 0, max: 10000 })
})

// Product list config arbitrary
const productListConfigArbitrary = fc.record({
  title: fc.option(fc.string({ minLength: 0, maxLength: 50 }), { nil: undefined }),
  showMore: fc.boolean(),
  layout: fc.constantFrom('grid', 'list', 'scroll'),
  columns: fc.constantFrom(1, 2, 3),
  products: fc.array(productArbitrary, { minLength: 1, maxLength: 20 }),
  showPrice: fc.boolean(),
  showSales: fc.boolean()
})

// Category item arbitrary
const categoryItemArbitrary = fc.record({
  id: fc.uuid(),
  name: fc.string({ minLength: 1, maxLength: 20 }),
  icon: fc.webUrl()
})

// Category nav config arbitrary
const categoryNavConfigArbitrary = fc.record({
  list: fc.array(categoryItemArbitrary, { minLength: 1, maxLength: 10 }),
  layout: fc.constantFrom('grid', 'scroll'),
  columns: fc.constantFrom(3, 4, 5),
  showBackground: fc.boolean(),
  iconSize: fc.integer({ min: 40, max: 120 })
})

// Image ad config arbitrary
const imageAdConfigArbitrary = fc.record({
  image: fc.webUrl(),
  url: fc.option(fc.webUrl(), { nil: undefined }),
  height: fc.integer({ min: 100, max: 400 }),
  borderRadius: fc.integer({ min: 0, max: 32 })
})

// Notice item arbitrary
const noticeItemArbitrary = fc.record({
  content: fc.string({ minLength: 1, maxLength: 200 }),
  url: fc.option(fc.webUrl(), { nil: undefined })
})

// Notice config arbitrary
const noticeConfigArbitrary = fc.record({
  list: fc.array(noticeItemArbitrary, { minLength: 1, maxLength: 10 }),
  icon: fc.constantFrom('volume-o', 'bullhorn-o', 'info-o'),
  iconColor: fc.hexaString({ minLength: 6, maxLength: 6 }).map(s => '#' + s),
  backgroundColor: fc.hexaString({ minLength: 6, maxLength: 6 }).map(s => '#' + s),
  scrollDirection: fc.constantFrom('vertical', 'horizontal')
})

// Rich text config arbitrary
const richTextConfigArbitrary = fc.record({
  content: fc.string({ minLength: 1, maxLength: 5000 }),
  backgroundColor: fc.hexaString({ minLength: 6, maxLength: 6 }).map(s => '#' + s),
  padding: fc.integer({ min: 0, max: 48 }),
  showBackground: fc.boolean()
})

// DIY component arbitrary
const diyComponentArbitrary = fc.oneof(
  fc.record({
    id: fc.uuid(),
    type: fc.constant('banner'),
    config: bannerConfigArbitrary
  }),
  fc.record({
    id: fc.uuid(),
    type: fc.constant('product-list'),
    config: productListConfigArbitrary
  }),
  fc.record({
    id: fc.uuid(),
    type: fc.constant('category-nav'),
    config: categoryNavConfigArbitrary
  }),
  fc.record({
    id: fc.uuid(),
    type: fc.constant('image-ad'),
    config: imageAdConfigArbitrary
  }),
  fc.record({
    id: fc.uuid(),
    type: fc.constant('notice'),
    config: noticeConfigArbitrary
  }),
  fc.record({
    id: fc.uuid(),
    type: fc.constant('rich-text'),
    config: richTextConfigArbitrary
  })
)

// DIY page config arbitrary
const diyPageConfigArbitrary = fc.record({
  id: fc.uuid(),
  name: fc.string({ minLength: 1, maxLength: 50 }),
  type: fc.constant('home'),
  components: fc.array(diyComponentArbitrary, { minLength: 0, maxLength: 20 })
})

describe('DIY Components - Property Tests', () => {
  /**
   * Property 11: DIY Component Rendering
   * 
   * *For any* valid DIY page configuration, all configured components
   * should be rendered in the correct order with their specified properties.
   * 
   * **Validates: Requirements 3.2**
   */
  describe('Property 11: DIY Component Rendering', () => {
    it('should render all valid components in the correct order', () => {
      fc.assert(
        fc.property(
          diyPageConfigArbitrary,
          (diyConfig) => {
            const rendered = renderDiyPage(diyConfig)
            return checkRenderOrder(diyConfig.components, rendered)
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve all specified properties in rendered components', () => {
      fc.assert(
        fc.property(
          diyPageConfigArbitrary,
          (diyConfig) => {
            const rendered = renderDiyPage(diyConfig)
            
            // For each rendered component, check that original config is preserved
            for (const renderedComponent of rendered) {
              const originalComponent = diyConfig.components[renderedComponent.index]
              if (!checkConfigProperties(renderedComponent, originalComponent.config)) {
                return false
              }
            }
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should assign correct component names based on type', () => {
      fc.assert(
        fc.property(
          diyPageConfigArbitrary,
          (diyConfig) => {
            const rendered = renderDiyPage(diyConfig)
            
            for (const component of rendered) {
              const expectedName = DIY_COMPONENT_TYPES[component.type]
              if (component.componentName !== expectedName) {
                return false
              }
            }
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should merge default config with provided config', () => {
      fc.assert(
        fc.property(
          diyComponentArbitrary,
          (component) => {
            const diyConfig = { components: [component] }
            const rendered = renderDiyPage(diyConfig)
            
            if (rendered.length !== 1) return false
            
            const defaults = DIY_COMPONENT_DEFAULTS[component.type]
            const renderedConfig = rendered[0].config
            
            // All default keys should be present
            for (const key of Object.keys(defaults)) {
              if (!(key in renderedConfig)) {
                return false
              }
            }
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should skip components with unknown types', () => {
      fc.assert(
        fc.property(
          fc.array(
            fc.oneof(
              diyComponentArbitrary,
              fc.record({
                id: fc.uuid(),
                type: fc.constantFrom('unknown', 'invalid', 'custom'),
                config: fc.object()
              })
            ),
            { minLength: 1, maxLength: 10 }
          ),
          (components) => {
            const diyConfig = { components }
            const rendered = renderDiyPage(diyConfig)
            
            // Count valid components
            const validCount = components.filter(c => 
              c && c.type && DIY_COMPONENT_TYPES[c.type]
            ).length
            
            return rendered.length === validCount
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should handle empty component array', () => {
      const diyConfig = { components: [] }
      const rendered = renderDiyPage(diyConfig)
      expect(rendered).toEqual([])
    })

    it('should handle null/undefined config', () => {
      expect(renderDiyPage(null)).toEqual([])
      expect(renderDiyPage(undefined)).toEqual([])
      expect(renderDiyPage({})).toEqual([])
    })

    it('should validate component configs correctly', () => {
      fc.assert(
        fc.property(
          diyComponentArbitrary,
          (component) => {
            const diyConfig = { components: [component] }
            const rendered = renderDiyPage(diyConfig)
            
            if (rendered.length !== 1) return false
            
            // All generated components should be valid
            return rendered[0].isValid === true
          }
        ),
        { numRuns: 100 }
      )
    })
  })

  /**
   * Additional tests for component-specific rendering
   */
  describe('Component-Specific Rendering', () => {
    it('banner component should have list property', () => {
      fc.assert(
        fc.property(
          bannerConfigArbitrary,
          (config) => {
            const component = { type: 'banner', config }
            const diyConfig = { components: [component] }
            const rendered = renderDiyPage(diyConfig)
            
            return rendered.length === 1 && 
                   Array.isArray(rendered[0].config.list) &&
                   rendered[0].config.list.length > 0
          }
        ),
        { numRuns: 100 }
      )
    })

    it('product-list component should have products property', () => {
      fc.assert(
        fc.property(
          productListConfigArbitrary,
          (config) => {
            const component = { type: 'product-list', config }
            const diyConfig = { components: [component] }
            const rendered = renderDiyPage(diyConfig)
            
            return rendered.length === 1 && 
                   Array.isArray(rendered[0].config.products) &&
                   rendered[0].config.products.length > 0
          }
        ),
        { numRuns: 100 }
      )
    })

    it('category-nav component should have list property', () => {
      fc.assert(
        fc.property(
          categoryNavConfigArbitrary,
          (config) => {
            const component = { type: 'category-nav', config }
            const diyConfig = { components: [component] }
            const rendered = renderDiyPage(diyConfig)
            
            return rendered.length === 1 && 
                   Array.isArray(rendered[0].config.list) &&
                   rendered[0].config.list.length > 0
          }
        ),
        { numRuns: 100 }
      )
    })

    it('notice component should have list property', () => {
      fc.assert(
        fc.property(
          noticeConfigArbitrary,
          (config) => {
            const component = { type: 'notice', config }
            const diyConfig = { components: [component] }
            const rendered = renderDiyPage(diyConfig)
            
            return rendered.length === 1 && 
                   Array.isArray(rendered[0].config.list) &&
                   rendered[0].config.list.length > 0
          }
        ),
        { numRuns: 100 }
      )
    })

    it('rich-text component should have content property', () => {
      fc.assert(
        fc.property(
          richTextConfigArbitrary,
          (config) => {
            const component = { type: 'rich-text', config }
            const diyConfig = { components: [component] }
            const rendered = renderDiyPage(diyConfig)
            
            return rendered.length === 1 && 
                   typeof rendered[0].config.content === 'string'
          }
        ),
        { numRuns: 100 }
      )
    })

    it('image-ad component should have image property', () => {
      fc.assert(
        fc.property(
          imageAdConfigArbitrary,
          (config) => {
            const component = { type: 'image-ad', config }
            const diyConfig = { components: [component] }
            const rendered = renderDiyPage(diyConfig)
            
            return rendered.length === 1 && 
                   typeof rendered[0].config.image === 'string'
          }
        ),
        { numRuns: 100 }
      )
    })
  })

  /**
   * Test utility functions
   */
  describe('DIY Utility Functions', () => {
    it('getComponentName should return correct name for all types', () => {
      for (const [type, name] of Object.entries(DIY_COMPONENT_TYPES)) {
        expect(getComponentName(type)).toBe(name)
      }
    })

    it('getComponentName should return null for unknown types', () => {
      expect(getComponentName('unknown')).toBeNull()
      expect(getComponentName('')).toBeNull()
      expect(getComponentName(null)).toBeNull()
    })

    it('getDefaultConfig should return defaults for all types', () => {
      for (const type of Object.keys(DIY_COMPONENT_TYPES)) {
        const defaults = getDefaultConfig(type)
        expect(defaults).toBeDefined()
        expect(typeof defaults).toBe('object')
      }
    })

    it('mergeConfig should preserve user config over defaults', () => {
      fc.assert(
        fc.property(
          fc.constantFrom(...Object.keys(DIY_COMPONENT_TYPES)),
          fc.object(),
          (type, userConfig) => {
            const merged = mergeConfig(type, userConfig)
            
            // User config values should be preserved
            for (const [key, value] of Object.entries(userConfig)) {
              if (merged[key] !== value) {
                // Check for object equality
                if (typeof value === 'object' && value !== null) {
                  if (JSON.stringify(merged[key]) !== JSON.stringify(value)) {
                    return false
                  }
                } else {
                  return false
                }
              }
            }
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })
  })
})
