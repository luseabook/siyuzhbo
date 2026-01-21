/**
 * DIY 组件添加属性测试
 * Property 1: Component Addition Preserves List Integrity
 * Validates: Requirements 1.1, 1.2, 1.3
 * 
 * **Feature: diy-enhancement, Property 1: Component Addition Preserves List Integrity**
 */

import { describe, it, expect } from 'vitest'
import * as fc from 'fast-check'
import type { ComponentType, DIYComponent, BaseComponentProps } from './types'
import { createComponent, generateComponentId, getDefaultProps } from './defaults'

/**
 * Marketing component types (coupon, seckill, groupBuy)
 * These are the components being tested per Requirements 1.1, 1.2, 1.3
 */
const marketingComponentTypes: ComponentType[] = ['coupon', 'seckill', 'groupBuy']

/**
 * All valid component types for testing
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
 * Arbitrary for generating marketing component types
 */
const marketingTypeArb = fc.constantFrom(...marketingComponentTypes)

/**
 * Arbitrary for generating any valid component type
 */
const componentTypeArb = fc.constantFrom(...allComponentTypes)

/**
 * Arbitrary for generating a component list of random length
 */
const componentListArb = fc.array(
  componentTypeArb.map(type => createComponent(type)),
  { minLength: 0, maxLength: 20 }
)

/**
 * Simulates adding a component to a list
 * This mirrors the actual behavior in the DIY editor
 */
function addComponentToList(
  list: DIYComponent<BaseComponentProps>[],
  componentType: ComponentType
): DIYComponent<BaseComponentProps>[] {
  const newComponent = createComponent(componentType)
  return [...list, newComponent]
}

/**
 * Checks if a component exists in the list by ID
 */
function componentExistsInList(
  list: DIYComponent<BaseComponentProps>[],
  componentId: string
): boolean {
  return list.some(c => c.id === componentId)
}

/**
 * Checks if a component with the given type exists in the list
 */
function componentTypeExistsInList(
  list: DIYComponent<BaseComponentProps>[],
  componentType: ComponentType
): boolean {
  return list.some(c => c.type === componentType)
}

describe('DIY Component Addition', () => {
  /**
   * **Feature: diy-enhancement, Property 1: Component Addition Preserves List Integrity**
   * **Validates: Requirements 1.1, 1.2, 1.3**
   * 
   * *For any* component type and any existing component list, adding a new component 
   * to the list should result in the list length increasing by exactly one, 
   * and the new component should be present in the list with the correct type.
   */
  describe('Property 1: Component Addition Preserves List Integrity', () => {
    it('should increase list length by exactly one when adding any component', () => {
      fc.assert(
        fc.property(
          componentListArb,
          componentTypeArb,
          (existingList, componentType) => {
            const originalLength = existingList.length
            const newList = addComponentToList(existingList, componentType)
            
            // List length should increase by exactly 1
            expect(newList.length).toBe(originalLength + 1)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should add component with correct type to the list', () => {
      fc.assert(
        fc.property(
          componentListArb,
          componentTypeArb,
          (existingList, componentType) => {
            const newList = addComponentToList(existingList, componentType)
            const addedComponent = newList[newList.length - 1]
            
            // The added component should have the correct type
            expect(addedComponent.type).toBe(componentType)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should generate unique ID for each added component', () => {
      fc.assert(
        fc.property(
          componentListArb,
          componentTypeArb,
          (existingList, componentType) => {
            const newList = addComponentToList(existingList, componentType)
            const addedComponent = newList[newList.length - 1]
            
            // The added component should have a unique ID
            expect(addedComponent.id).toBeTruthy()
            expect(typeof addedComponent.id).toBe('string')
            
            // ID should not exist in the original list
            const existingIds = existingList.map(c => c.id)
            expect(existingIds.includes(addedComponent.id)).toBe(false)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve existing components when adding new one', () => {
      fc.assert(
        fc.property(
          componentListArb,
          componentTypeArb,
          (existingList, componentType) => {
            const newList = addComponentToList(existingList, componentType)
            
            // All existing components should still be present
            existingList.forEach((existingComponent, index) => {
              expect(newList[index]).toEqual(existingComponent)
            })
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should add component with valid default props', () => {
      fc.assert(
        fc.property(
          componentListArb,
          componentTypeArb,
          (existingList, componentType) => {
            const newList = addComponentToList(existingList, componentType)
            const addedComponent = newList[newList.length - 1]
            
            // The added component should have valid props
            expect(addedComponent.props).toBeDefined()
            expect(typeof addedComponent.props).toBe('object')
            
            // Should have base props
            expect('marginTop' in addedComponent.props).toBe(true)
            expect('marginBottom' in addedComponent.props).toBe(true)
            expect('marginLeft' in addedComponent.props).toBe(true)
            expect('marginRight' in addedComponent.props).toBe(true)
            expect('backgroundColor' in addedComponent.props).toBe(true)
            expect('backgroundImage' in addedComponent.props).toBe(true)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should set isHidden to false for newly added components', () => {
      fc.assert(
        fc.property(
          componentListArb,
          componentTypeArb,
          (existingList, componentType) => {
            const newList = addComponentToList(existingList, componentType)
            const addedComponent = newList[newList.length - 1]
            
            // Newly added components should not be hidden
            expect(addedComponent.isHidden).toBe(false)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })
  })

  /**
   * Specific tests for marketing components (coupon, seckill, groupBuy)
   * These directly validate Requirements 1.1, 1.2, 1.3
   */
  describe('Marketing Components Addition (Requirements 1.1, 1.2, 1.3)', () => {
    it('should correctly add coupon component (Requirement 1.1)', () => {
      fc.assert(
        fc.property(componentListArb, (existingList) => {
          const newList = addComponentToList(existingList, 'coupon')
          const addedComponent = newList[newList.length - 1]
          
          expect(newList.length).toBe(existingList.length + 1)
          expect(addedComponent.type).toBe('coupon')
          expect(addedComponent.name).toBe('优惠券')
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should correctly add seckill component (Requirement 1.2)', () => {
      fc.assert(
        fc.property(componentListArb, (existingList) => {
          const newList = addComponentToList(existingList, 'seckill')
          const addedComponent = newList[newList.length - 1]
          
          expect(newList.length).toBe(existingList.length + 1)
          expect(addedComponent.type).toBe('seckill')
          expect(addedComponent.name).toBe('秒杀')
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should correctly add groupBuy component (Requirement 1.3)', () => {
      fc.assert(
        fc.property(componentListArb, (existingList) => {
          const newList = addComponentToList(existingList, 'groupBuy')
          const addedComponent = newList[newList.length - 1]
          
          expect(newList.length).toBe(existingList.length + 1)
          expect(addedComponent.type).toBe('groupBuy')
          expect(addedComponent.name).toBe('拼团')
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should add any marketing component with correct properties', () => {
      fc.assert(
        fc.property(
          componentListArb,
          marketingTypeArb,
          (existingList, marketingType) => {
            const newList = addComponentToList(existingList, marketingType)
            const addedComponent = newList[newList.length - 1]
            
            // Verify list integrity
            expect(newList.length).toBe(existingList.length + 1)
            expect(addedComponent.type).toBe(marketingType)
            
            // Verify marketing-specific props exist
            const props = addedComponent.props as Record<string, unknown>
            expect('title' in props).toBe(true)
            expect('showTitle' in props).toBe(true)
            expect('layout' in props).toBe(true)
            expect('limit' in props).toBe(true)
            expect('themeColor' in props).toBe(true)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })
  })

  describe('Component ID Generation', () => {
    it('should generate unique IDs across multiple additions', () => {
      fc.assert(
        fc.property(
          fc.array(componentTypeArb, { minLength: 2, maxLength: 50 }),
          (componentTypes) => {
            let list: DIYComponent<BaseComponentProps>[] = []
            const ids = new Set<string>()
            
            componentTypes.forEach(type => {
              list = addComponentToList(list, type)
              const newId = list[list.length - 1].id
              
              // Each ID should be unique
              expect(ids.has(newId)).toBe(false)
              ids.add(newId)
            })
            
            // All IDs should be unique
            expect(ids.size).toBe(componentTypes.length)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should generate IDs with expected format', () => {
      fc.assert(
        fc.property(componentTypeArb, (componentType) => {
          const component = createComponent(componentType)
          
          // ID should start with 'comp_'
          expect(component.id.startsWith('comp_')).toBe(true)
          
          // ID should contain timestamp and random string
          const parts = component.id.split('_')
          expect(parts.length).toBe(3)
          
          return true
        }),
        { numRuns: 100 }
      )
    })
  })
})
