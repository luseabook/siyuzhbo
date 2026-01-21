/**
 * DIY 组件类型属性测试
 * Property 2: All Components Have Base Props
 * Validates: Requirements 5.1, 5.2
 * 
 * **Feature: diy-enhancement, Property 2: All Components Have Base Props**
 */

import { describe, it, expect } from 'vitest'
import * as fc from 'fast-check'
import {
  ComponentType,
  BaseComponentProps,
  isValidComponentType
} from './types'
import {
  componentDefaultProps,
  componentConfigs,
  getDefaultProps
} from './defaults'

/**
 * All valid component types
 */
const allComponentTypes: ComponentType[] = [
  'banner', 'search', 'notice', 'title', 'richText', 'imageAd',
  'productList', 'categoryNav',
  'coupon', 'seckill', 'groupBuy', 'bargain',
  'liveEntry',
  'video',
  'magicCube', 'navMenu', 'divider', 'blank'
]

/**
 * Arbitrary for generating valid component types
 */
const componentTypeArb = fc.constantFrom(...allComponentTypes)

/**
 * Check if an object has all base props defined (they can be undefined but the key should exist or have a default)
 */
function hasAllBaseProps(props: Record<string, unknown>): boolean {
  // Base props are optional, so we check if they are either present or the object is valid
  // The key insight is that all default props should include the base props structure
  const basePropsKeys: (keyof BaseComponentProps)[] = [
    'marginTop',
    'marginBottom',
    'marginLeft',
    'marginRight',
    'backgroundColor',
    'backgroundImage'
  ]
  
  // Check that all base prop keys exist in the props object
  return basePropsKeys.every(key => key in props)
}

describe('DIY Component Types', () => {
  /**
   * **Feature: diy-enhancement, Property 2: All Components Have Base Props**
   * **Validates: Requirements 5.1, 5.2**
   * 
   * *For any* component type, the component's props should include margin (top, bottom, left, right) 
   * and background (color, image) configuration options.
   */
  describe('Property 2: All Components Have Base Props', () => {
    it('should have all base props for any component type', () => {
      fc.assert(
        fc.property(componentTypeArb, (componentType) => {
          const defaultProps = getDefaultProps(componentType)
          
          // Verify the props object exists
          expect(defaultProps).toBeDefined()
          expect(typeof defaultProps).toBe('object')
          
          // Verify all base props are present
          expect(hasAllBaseProps(defaultProps as Record<string, unknown>)).toBe(true)
          
          // Verify specific base props exist with correct types
          expect('marginTop' in defaultProps).toBe(true)
          expect('marginBottom' in defaultProps).toBe(true)
          expect('marginLeft' in defaultProps).toBe(true)
          expect('marginRight' in defaultProps).toBe(true)
          expect('backgroundColor' in defaultProps).toBe(true)
          expect('backgroundImage' in defaultProps).toBe(true)
          
          // Verify margin values are numbers
          expect(typeof defaultProps.marginTop).toBe('number')
          expect(typeof defaultProps.marginBottom).toBe('number')
          expect(typeof defaultProps.marginLeft).toBe('number')
          expect(typeof defaultProps.marginRight).toBe('number')
          
          // Verify background values are strings
          expect(typeof defaultProps.backgroundColor).toBe('string')
          expect(typeof defaultProps.backgroundImage).toBe('string')
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should have base props in componentDefaultProps mapping for all types', () => {
      fc.assert(
        fc.property(componentTypeArb, (componentType) => {
          // Verify the component type exists in the mapping
          expect(componentType in componentDefaultProps).toBe(true)
          
          const props = componentDefaultProps[componentType]
          expect(hasAllBaseProps(props as Record<string, unknown>)).toBe(true)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should have base props in componentConfigs for all types', () => {
      fc.assert(
        fc.property(componentTypeArb, (componentType) => {
          const config = componentConfigs.find(c => c.type === componentType)
          
          // Verify config exists
          expect(config).toBeDefined()
          
          if (config) {
            expect(hasAllBaseProps(config.defaultProps as Record<string, unknown>)).toBe(true)
          }
          
          return true
        }),
        { numRuns: 100 }
      )
    })
  })

  describe('Component Type Validation', () => {
    it('should validate all known component types', () => {
      fc.assert(
        fc.property(componentTypeArb, (componentType) => {
          expect(isValidComponentType(componentType)).toBe(true)
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should reject invalid component types', () => {
      fc.assert(
        fc.property(
          fc.string().filter(s => !allComponentTypes.includes(s as ComponentType)),
          (invalidType) => {
            expect(isValidComponentType(invalidType)).toBe(false)
            return true
          }
        ),
        { numRuns: 100 }
      )
    })
  })

  describe('Component Configs Completeness', () => {
    it('should have a config for every component type', () => {
      allComponentTypes.forEach(type => {
        const config = componentConfigs.find(c => c.type === type)
        expect(config).toBeDefined()
        expect(config?.type).toBe(type)
        expect(config?.name).toBeTruthy()
        expect(config?.icon).toBeTruthy()
        expect(config?.group).toBeTruthy()
        expect(config?.defaultProps).toBeDefined()
      })
    })

    it('should have unique component types in configs', () => {
      const types = componentConfigs.map(c => c.type)
      const uniqueTypes = new Set(types)
      expect(types.length).toBe(uniqueTypes.size)
    })
  })
})
