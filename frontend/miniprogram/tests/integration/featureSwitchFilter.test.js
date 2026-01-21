// tests/integration/featureSwitchFilter.test.js
// Property-based tests for feature switch component filtering
// **Feature: diy-miniprogram-fix, Property 3: Feature Switch Controls Component Visibility**
// **Validates: Requirements 4.1, 4.2, 5.1, 5.2, 6.1, 6.2, 7.1, 7.2, 12.3, 12.4**

import { describe, it, expect } from 'vitest'
import * as fc from 'fast-check'

// Component type to feature switch mapping
const COMPONENT_FEATURE_MAP = {
  'coupon': 'coupon',
  'seckill': 'seckill',
  'group-buy': 'combination',
  'live-entry': 'live'
}

// Feature switch logic (mirrors store/featureSwitch.js)
function isFeatureEnabled(config, feature) {
  if (!config) return true

  // Review mode overrides: hide live, distribution, seckill, combination
  if (config.review_mode === true) {
    if (feature === 'live' || feature === 'distribution' || 
        feature === 'seckill' || feature === 'combination') {
      return false
    }
  }

  const featureKey = `enable_${feature}`
  return config[featureKey] !== false
}

// Process components function (mirrors pages/index/index.js)
function processComponents(components, featureSwitchConfig) {
  if (!components || !Array.isArray(components)) {
    return []
  }
  
  return components
    .filter(component => {
      const featureName = COMPONENT_FEATURE_MAP[component.type]
      if (!featureName) {
        return true
      }
      return isFeatureEnabled(featureSwitchConfig, featureName)
    })
    .map((component, index) => ({
      ...component,
      _id: component.id || `component_${index}`,
      _index: index
    }))
}

// Arbitrary generators
const featureSwitchConfigArbitrary = fc.record({
  review_mode: fc.boolean(),
  enable_live: fc.boolean(),
  enable_distribution: fc.boolean(),
  enable_coupon: fc.boolean(),
  enable_red_packet: fc.boolean(),
  enable_seckill: fc.boolean(),
  enable_combination: fc.boolean(),
  enable_integral: fc.boolean(),
  enable_lottery: fc.boolean(),
  enable_feedback: fc.boolean()
})

const componentTypeArbitrary = fc.constantFrom(
  'banner', 'product-list', 'category-nav', 'image-ad', 'notice', 'rich-text',
  'search', 'title', 'coupon', 'seckill', 'group-buy', 'live-entry',
  'video', 'magic-cube', 'nav-menu', 'divider', 'blank'
)

const componentArbitrary = fc.record({
  type: componentTypeArbitrary,
  id: fc.string({ minLength: 1, maxLength: 20 }).filter(s => /^[a-zA-Z0-9_-]+$/.test(s)),
  config: fc.record({
    title: fc.option(fc.string()),
    limit: fc.option(fc.integer({ min: 1, max: 10 }))
  })
})

const componentsListArbitrary = fc.array(componentArbitrary, { minLength: 0, maxLength: 10 })

describe('Feature Switch Component Filtering - Property Tests', () => {
  /**
   * **Feature: diy-miniprogram-fix, Property 3: Feature Switch Controls Component Visibility**
   * 
   * *For any* DIY component that requires a feature switch (coupon, seckill, group-buy, live-entry),
   * when the corresponding feature switch is disabled, the component should be filtered out
   * from the rendered list.
   * 
   * **Validates: Requirements 4.1, 4.2, 5.1, 5.2, 6.1, 6.2, 7.1, 7.2, 12.3, 12.4**
   */
  describe('Property 3: Feature Switch Controls Component Visibility', () => {
    it('should filter out coupon components when enable_coupon is false', () => {
      fc.assert(
        fc.property(
          componentsListArbitrary,
          featureSwitchConfigArbitrary.filter(config => config.enable_coupon === false),
          (components, config) => {
            const processed = processComponents(components, config)
            
            // No coupon components should be in the result
            const hasCoupon = processed.some(c => c.type === 'coupon')
            return !hasCoupon
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should filter out seckill components when enable_seckill is false', () => {
      fc.assert(
        fc.property(
          componentsListArbitrary,
          featureSwitchConfigArbitrary.filter(config => 
            config.review_mode === false && config.enable_seckill === false
          ),
          (components, config) => {
            const processed = processComponents(components, config)
            
            const hasSeckill = processed.some(c => c.type === 'seckill')
            return !hasSeckill
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should filter out group-buy components when enable_combination is false', () => {
      fc.assert(
        fc.property(
          componentsListArbitrary,
          featureSwitchConfigArbitrary.filter(config => 
            config.review_mode === false && config.enable_combination === false
          ),
          (components, config) => {
            const processed = processComponents(components, config)
            
            const hasGroupBuy = processed.some(c => c.type === 'group-buy')
            return !hasGroupBuy
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should filter out live-entry components when enable_live is false', () => {
      fc.assert(
        fc.property(
          componentsListArbitrary,
          featureSwitchConfigArbitrary.filter(config => 
            config.review_mode === false && config.enable_live === false
          ),
          (components, config) => {
            const processed = processComponents(components, config)
            
            const hasLiveEntry = processed.some(c => c.type === 'live-entry')
            return !hasLiveEntry
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should filter out seckill, group-buy, live-entry when review_mode is true', () => {
      fc.assert(
        fc.property(
          componentsListArbitrary,
          featureSwitchConfigArbitrary.filter(config => config.review_mode === true),
          (components, config) => {
            const processed = processComponents(components, config)
            
            // These should all be filtered out in review mode
            const hasSeckill = processed.some(c => c.type === 'seckill')
            const hasGroupBuy = processed.some(c => c.type === 'group-buy')
            const hasLiveEntry = processed.some(c => c.type === 'live-entry')
            
            return !hasSeckill && !hasGroupBuy && !hasLiveEntry
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should keep coupon components in review mode (coupon not affected by review mode)', () => {
      fc.assert(
        fc.property(
          fc.array(fc.constant({ type: 'coupon', id: 'coupon_1', config: {} }), { minLength: 1, maxLength: 3 }),
          featureSwitchConfigArbitrary.filter(config => 
            config.review_mode === true && config.enable_coupon === true
          ),
          (components, config) => {
            const processed = processComponents(components, config)
            
            // Coupon should still be present (not affected by review mode)
            const hasCoupon = processed.some(c => c.type === 'coupon')
            return hasCoupon
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should keep all components when all features are enabled and not in review mode', () => {
      fc.assert(
        fc.property(
          componentsListArbitrary,
          featureSwitchConfigArbitrary.filter(config => 
            config.review_mode === false &&
            config.enable_live === true &&
            config.enable_coupon === true &&
            config.enable_seckill === true &&
            config.enable_combination === true
          ),
          (components, config) => {
            const processed = processComponents(components, config)
            
            // All components should be present
            return processed.length === components.length
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve non-feature-controlled components regardless of config', () => {
      const nonControlledTypes = ['banner', 'product-list', 'category-nav', 'image-ad', 
                                   'notice', 'rich-text', 'search', 'title', 'video', 
                                   'magic-cube', 'nav-menu', 'divider', 'blank']
      
      fc.assert(
        fc.property(
          fc.array(
            fc.record({
              type: fc.constantFrom(...nonControlledTypes),
              id: fc.string({ minLength: 1, maxLength: 10 }).filter(s => /^[a-z0-9]+$/.test(s)),
              config: fc.constant({})
            }),
            { minLength: 1, maxLength: 5 }
          ),
          featureSwitchConfigArbitrary,
          (components, config) => {
            const processed = processComponents(components, config)
            
            // All non-controlled components should be preserved
            return processed.length === components.length
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should correctly count filtered components', () => {
      fc.assert(
        fc.property(
          componentsListArbitrary,
          featureSwitchConfigArbitrary,
          (components, config) => {
            const processed = processComponents(components, config)
            
            // Count expected filtered components
            let expectedFiltered = 0
            components.forEach(c => {
              const featureName = COMPONENT_FEATURE_MAP[c.type]
              if (featureName && !isFeatureEnabled(config, featureName)) {
                expectedFiltered++
              }
            })
            
            return processed.length === components.length - expectedFiltered
          }
        ),
        { numRuns: 100 }
      )
    })
  })

  describe('Component Index Preservation', () => {
    it('should assign correct _index to filtered components', () => {
      fc.assert(
        fc.property(
          componentsListArbitrary,
          featureSwitchConfigArbitrary,
          (components, config) => {
            const processed = processComponents(components, config)
            
            // Each component should have sequential _index
            for (let i = 0; i < processed.length; i++) {
              if (processed[i]._index !== i) return false
            }
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve original id or generate _id', () => {
      fc.assert(
        fc.property(
          componentsListArbitrary,
          featureSwitchConfigArbitrary,
          (components, config) => {
            const processed = processComponents(components, config)
            
            // Each component should have _id
            return processed.every(c => c._id !== undefined && c._id !== null)
          }
        ),
        { numRuns: 100 }
      )
    })
  })
})
