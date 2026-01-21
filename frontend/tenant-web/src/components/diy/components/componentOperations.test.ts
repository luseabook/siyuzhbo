/**
 * DIY 组件操作属性测试
 * Property-Based Testing for Component Operations
 * 
 * **Feature: diy-enhancement, Properties 18-21: Component Operations**
 * **Validates: Requirements 12.2-12.5**
 */

import { describe, it, expect } from 'vitest'
import * as fc from 'fast-check'
import type { ComponentType, DIYComponent, BaseComponentProps } from './types'
import { createComponent } from './defaults'

// ============ Component Types ============

const allComponentTypes: ComponentType[] = [
  'banner', 'search', 'notice', 'title', 'richText', 'imageAd',
  'productList', 'categoryNav',
  'coupon', 'seckill', 'groupBuy', 'bargain',
  'liveEntry',
  'video',
  'magicCube', 'navMenu', 'divider', 'blank'
]

// ============ Arbitraries ============

/**
 * Arbitrary for generating any valid component type
 */
const componentTypeArb = fc.constantFrom(...allComponentTypes)

/**
 * Arbitrary for generating a component with optional isHidden state
 */
const componentArb = componentTypeArb.chain(type => 
  fc.boolean().map(isHidden => {
    const comp = createComponent(type)
    return { ...comp, isHidden }
  })
)

/**
 * Arbitrary for generating a component list with at least minLength components
 */
const componentListArb = (minLength: number, maxLength: number = 20) =>
  fc.array(componentArb, { minLength, maxLength })

/**
 * Arbitrary for generating a valid index within a list
 */
const validIndexArb = (listLength: number) =>
  fc.integer({ min: 0, max: Math.max(0, listLength - 1) })

// ============ Component Operation Functions ============

/**
 * Move a component up or down in the list
 * Returns the new list and the new index of the moved component
 */
function moveComponent(
  list: DIYComponent<BaseComponentProps>[],
  index: number,
  direction: 'up' | 'down'
): { newList: DIYComponent<BaseComponentProps>[]; newIndex: number } {
  const newIndex = direction === 'up' ? index - 1 : index + 1
  
  // Boundary check
  if (newIndex < 0 || newIndex >= list.length) {
    return { newList: [...list], newIndex: index }
  }
  
  const newList = [...list]
  const [removed] = newList.splice(index, 1)
  newList.splice(newIndex, 0, removed)
  
  return { newList, newIndex }
}

/**
 * Copy a component and insert the copy after the original
 * Returns the new list and the index of the copied component
 */
function copyComponent(
  list: DIYComponent<BaseComponentProps>[],
  index: number
): { newList: DIYComponent<BaseComponentProps>[]; copyIndex: number } {
  if (index < 0 || index >= list.length) {
    return { newList: [...list], copyIndex: -1 }
  }
  
  const original = list[index]
  const copy: DIYComponent<BaseComponentProps> = {
    ...original,
    id: `comp_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`,
    props: { ...original.props }
  }
  
  const newList = [...list]
  newList.splice(index + 1, 0, copy)
  
  return { newList, copyIndex: index + 1 }
}

/**
 * Delete a component from the list
 * Returns the new list
 */
function deleteComponent(
  list: DIYComponent<BaseComponentProps>[],
  index: number
): DIYComponent<BaseComponentProps>[] {
  if (index < 0 || index >= list.length) {
    return [...list]
  }
  
  const newList = [...list]
  newList.splice(index, 1)
  return newList
}

/**
 * Toggle the isHidden state of a component
 * Returns the new list
 */
function toggleHide(
  list: DIYComponent<BaseComponentProps>[],
  index: number
): DIYComponent<BaseComponentProps>[] {
  if (index < 0 || index >= list.length) {
    return [...list]
  }
  
  const newList = [...list]
  newList[index] = {
    ...newList[index],
    isHidden: !newList[index].isHidden
  }
  return newList
}

// ============ Tests ============

describe('DIY Component Operations Property-Based Tests', () => {
  /**
   * **Feature: diy-enhancement, Property 18: Component Move Changes Order**
   * **Validates: Requirements 12.2**
   * 
   * *For any* component list with at least 2 components, moving a component 
   * up or down should change its position in the list by exactly one.
   */
  describe('Property 18: Component Move Changes Order', () => {
    it('should move component up by exactly one position', () => {
      fc.assert(
        fc.property(
          componentListArb(2, 20),
          (list) => {
            // Pick a valid index that can move up (not the first element)
            const index = Math.floor(Math.random() * (list.length - 1)) + 1
            
            const { newList, newIndex } = moveComponent(list, index, 'up')
            
            // Position should decrease by 1
            expect(newIndex).toBe(index - 1)
            
            // List length should remain the same
            expect(newList.length).toBe(list.length)
            
            // The moved component should be at the new position
            expect(newList[newIndex].id).toBe(list[index].id)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should move component down by exactly one position', () => {
      fc.assert(
        fc.property(
          componentListArb(2, 20),
          (list) => {
            // Pick a valid index that can move down (not the last element)
            const index = Math.floor(Math.random() * (list.length - 1))
            
            const { newList, newIndex } = moveComponent(list, index, 'down')
            
            // Position should increase by 1
            expect(newIndex).toBe(index + 1)
            
            // List length should remain the same
            expect(newList.length).toBe(list.length)
            
            // The moved component should be at the new position
            expect(newList[newIndex].id).toBe(list[index].id)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should not move first component up (boundary case)', () => {
      fc.assert(
        fc.property(
          componentListArb(1, 20),
          (list) => {
            const { newList, newIndex } = moveComponent(list, 0, 'up')
            
            // Position should remain 0
            expect(newIndex).toBe(0)
            
            // List should be unchanged
            expect(newList.length).toBe(list.length)
            expect(newList[0].id).toBe(list[0].id)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should not move last component down (boundary case)', () => {
      fc.assert(
        fc.property(
          componentListArb(1, 20),
          (list) => {
            const lastIndex = list.length - 1
            const { newList, newIndex } = moveComponent(list, lastIndex, 'down')
            
            // Position should remain the same
            expect(newIndex).toBe(lastIndex)
            
            // List should be unchanged
            expect(newList.length).toBe(list.length)
            expect(newList[lastIndex].id).toBe(list[lastIndex].id)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve all components when moving', () => {
      fc.assert(
        fc.property(
          componentListArb(2, 20),
          fc.constantFrom('up', 'down') as fc.Arbitrary<'up' | 'down'>,
          (list, direction) => {
            const index = direction === 'up' 
              ? Math.floor(Math.random() * (list.length - 1)) + 1
              : Math.floor(Math.random() * (list.length - 1))
            
            const { newList } = moveComponent(list, index, direction)
            
            // All original IDs should still be present
            const originalIds = new Set(list.map(c => c.id))
            const newIds = new Set(newList.map(c => c.id))
            
            expect(newIds.size).toBe(originalIds.size)
            originalIds.forEach(id => {
              expect(newIds.has(id)).toBe(true)
            })
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })
  })

  /**
   * **Feature: diy-enhancement, Property 19: Component Copy Creates Duplicate**
   * **Validates: Requirements 12.3**
   * 
   * *For any* component in a list, copying it should create a new component 
   * with a different ID but equivalent props, inserted after the original.
   */
  describe('Property 19: Component Copy Creates Duplicate', () => {
    it('should increase list length by exactly one when copying', () => {
      fc.assert(
        fc.property(
          componentListArb(1, 20),
          (list) => {
            const index = Math.floor(Math.random() * list.length)
            const originalLength = list.length
            
            const { newList } = copyComponent(list, index)
            
            expect(newList.length).toBe(originalLength + 1)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should insert copy immediately after the original', () => {
      fc.assert(
        fc.property(
          componentListArb(1, 20),
          (list) => {
            const index = Math.floor(Math.random() * list.length)
            
            const { newList, copyIndex } = copyComponent(list, index)
            
            // Copy should be at index + 1
            expect(copyIndex).toBe(index + 1)
            
            // Original should still be at the same index
            expect(newList[index].id).toBe(list[index].id)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should create copy with different ID', () => {
      fc.assert(
        fc.property(
          componentListArb(1, 20),
          (list) => {
            const index = Math.floor(Math.random() * list.length)
            const original = list[index]
            
            const { newList, copyIndex } = copyComponent(list, index)
            const copy = newList[copyIndex]
            
            // IDs should be different
            expect(copy.id).not.toBe(original.id)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should create copy with equivalent props', () => {
      fc.assert(
        fc.property(
          componentListArb(1, 20),
          (list) => {
            const index = Math.floor(Math.random() * list.length)
            const original = list[index]
            
            const { newList, copyIndex } = copyComponent(list, index)
            const copy = newList[copyIndex]
            
            // Type should be the same
            expect(copy.type).toBe(original.type)
            
            // Name should be the same
            expect(copy.name).toBe(original.name)
            
            // Props should be equivalent (deep equal)
            expect(copy.props).toEqual(original.props)
            
            // isHidden should be the same
            expect(copy.isHidden).toBe(original.isHidden)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve all original components when copying', () => {
      fc.assert(
        fc.property(
          componentListArb(1, 20),
          (list) => {
            const index = Math.floor(Math.random() * list.length)
            
            const { newList } = copyComponent(list, index)
            
            // All original components should still be present (by ID)
            list.forEach(original => {
              const found = newList.find(c => c.id === original.id)
              expect(found).toBeDefined()
              expect(found?.type).toBe(original.type)
              expect(found?.props).toEqual(original.props)
            })
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })
  })

  /**
   * **Feature: diy-enhancement, Property 20: Component Delete Removes from List**
   * **Validates: Requirements 12.4**
   * 
   * *For any* component in a list, deleting it should result in the list 
   * length decreasing by one and the component no longer being present.
   */
  describe('Property 20: Component Delete Removes from List', () => {
    it('should decrease list length by exactly one when deleting', () => {
      fc.assert(
        fc.property(
          componentListArb(1, 20),
          (list) => {
            const index = Math.floor(Math.random() * list.length)
            const originalLength = list.length
            
            const newList = deleteComponent(list, index)
            
            expect(newList.length).toBe(originalLength - 1)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should remove the component with the specified ID', () => {
      fc.assert(
        fc.property(
          componentListArb(1, 20),
          (list) => {
            const index = Math.floor(Math.random() * list.length)
            const deletedId = list[index].id
            
            const newList = deleteComponent(list, index)
            
            // The deleted component should not be in the new list
            const found = newList.find(c => c.id === deletedId)
            expect(found).toBeUndefined()
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve all other components when deleting', () => {
      fc.assert(
        fc.property(
          componentListArb(2, 20),
          (list) => {
            const index = Math.floor(Math.random() * list.length)
            const deletedId = list[index].id
            
            const newList = deleteComponent(list, index)
            
            // All other components should still be present
            list.forEach(original => {
              if (original.id !== deletedId) {
                const found = newList.find(c => c.id === original.id)
                expect(found).toBeDefined()
                expect(found?.type).toBe(original.type)
                expect(found?.props).toEqual(original.props)
              }
            })
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should maintain relative order of remaining components', () => {
      fc.assert(
        fc.property(
          componentListArb(3, 20),
          (list) => {
            const index = Math.floor(Math.random() * list.length)
            const deletedId = list[index].id
            
            const newList = deleteComponent(list, index)
            
            // Get the order of remaining components in original list
            const originalOrder = list
              .filter(c => c.id !== deletedId)
              .map(c => c.id)
            
            // Get the order in new list
            const newOrder = newList.map(c => c.id)
            
            // Orders should match
            expect(newOrder).toEqual(originalOrder)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should handle deleting from single-element list', () => {
      fc.assert(
        fc.property(
          componentArb,
          (component) => {
            const list = [component]
            
            const newList = deleteComponent(list, 0)
            
            expect(newList.length).toBe(0)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })
  })

  /**
   * **Feature: diy-enhancement, Property 21: Component Hide Toggles State**
   * **Validates: Requirements 12.5**
   * 
   * *For any* component, toggling hide should flip the isHidden property 
   * from true to false or false to true.
   */
  describe('Property 21: Component Hide Toggles State', () => {
    it('should flip isHidden from false to true', () => {
      fc.assert(
        fc.property(
          componentTypeArb,
          (type) => {
            const component = createComponent(type)
            component.isHidden = false
            const list = [component]
            
            const newList = toggleHide(list, 0)
            
            expect(newList[0].isHidden).toBe(true)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should flip isHidden from true to false', () => {
      fc.assert(
        fc.property(
          componentTypeArb,
          (type) => {
            const component = createComponent(type)
            component.isHidden = true
            const list = [component]
            
            const newList = toggleHide(list, 0)
            
            expect(newList[0].isHidden).toBe(false)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should toggle isHidden for any component in a list', () => {
      fc.assert(
        fc.property(
          componentListArb(1, 20),
          (list) => {
            const index = Math.floor(Math.random() * list.length)
            const originalHidden = list[index].isHidden
            
            const newList = toggleHide(list, index)
            
            // isHidden should be flipped
            expect(newList[index].isHidden).toBe(!originalHidden)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve component ID when toggling hide', () => {
      fc.assert(
        fc.property(
          componentListArb(1, 20),
          (list) => {
            const index = Math.floor(Math.random() * list.length)
            const originalId = list[index].id
            
            const newList = toggleHide(list, index)
            
            expect(newList[index].id).toBe(originalId)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve component props when toggling hide', () => {
      fc.assert(
        fc.property(
          componentListArb(1, 20),
          (list) => {
            const index = Math.floor(Math.random() * list.length)
            const originalProps = list[index].props
            
            const newList = toggleHide(list, index)
            
            expect(newList[index].props).toEqual(originalProps)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should not affect other components when toggling hide', () => {
      fc.assert(
        fc.property(
          componentListArb(2, 20),
          (list) => {
            const index = Math.floor(Math.random() * list.length)
            
            const newList = toggleHide(list, index)
            
            // All other components should be unchanged
            list.forEach((original, i) => {
              if (i !== index) {
                expect(newList[i].id).toBe(original.id)
                expect(newList[i].type).toBe(original.type)
                expect(newList[i].isHidden).toBe(original.isHidden)
                expect(newList[i].props).toEqual(original.props)
              }
            })
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should be idempotent when toggled twice', () => {
      fc.assert(
        fc.property(
          componentListArb(1, 20),
          (list) => {
            const index = Math.floor(Math.random() * list.length)
            const originalHidden = list[index].isHidden
            
            // Toggle twice
            const afterFirst = toggleHide(list, index)
            const afterSecond = toggleHide(afterFirst, index)
            
            // Should be back to original state
            expect(afterSecond[index].isHidden).toBe(originalHidden)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should maintain list length when toggling hide', () => {
      fc.assert(
        fc.property(
          componentListArb(1, 20),
          (list) => {
            const index = Math.floor(Math.random() * list.length)
            const originalLength = list.length
            
            const newList = toggleHide(list, index)
            
            expect(newList.length).toBe(originalLength)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })
  })
})
