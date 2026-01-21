/**
 * 历史管理器属性测试
 * Property-Based Testing for HistoryManager
 * 
 * **Feature: diy-enhancement, Properties 10-15: History Manager Properties**
 * **Validates: Requirements 8.1-8.6**
 */

import { describe, it, expect, beforeEach } from 'vitest'
import * as fc from 'fast-check'
import { HistoryManager, HistoryState } from './HistoryManager'
import type { DIYComponent, PageSettings, ComponentType } from './components/types'

// ============ Arbitraries ============

/**
 * Generate a valid component type
 */
const componentTypeArb: fc.Arbitrary<ComponentType> = fc.constantFrom(
  'banner', 'search', 'notice', 'title', 'richText', 'imageAd',
  'productList', 'categoryNav',
  'coupon', 'seckill', 'groupBuy', 'bargain',
  'liveEntry', 'video',
  'magicCube', 'navMenu', 'divider', 'blank'
)

/**
 * Generate a valid DIY component
 */
const diyComponentArb: fc.Arbitrary<DIYComponent> = fc.record({
  id: fc.uuid(),
  type: componentTypeArb,
  name: fc.string({ minLength: 1, maxLength: 50 }),
  props: fc.record({
    marginTop: fc.integer({ min: 0, max: 100 }),
    marginBottom: fc.integer({ min: 0, max: 100 }),
    marginLeft: fc.integer({ min: 0, max: 100 }),
    marginRight: fc.integer({ min: 0, max: 100 }),
    backgroundColor: fc.hexaString({ minLength: 6, maxLength: 6 }).map(s => `#${s}`),
    backgroundImage: fc.string({ maxLength: 200 })
  }),
  isHidden: fc.boolean()
})

/**
 * Generate valid page settings
 */
const pageSettingsArb: fc.Arbitrary<PageSettings> = fc.record({
  title: fc.string({ minLength: 1, maxLength: 100 }),
  backgroundColor: fc.hexaString({ minLength: 6, maxLength: 6 }).map(s => `#${s}`),
  backgroundImage: fc.string({ maxLength: 200 }),
  backgroundMode: fc.constantFrom('cover', 'contain', 'repeat')
})

/**
 * Generate a valid history state
 */
const historyStateArb: fc.Arbitrary<HistoryState> = fc.record({
  components: fc.array(diyComponentArb, { minLength: 0, maxLength: 10 }),
  pageSettings: pageSettingsArb,
  timestamp: fc.integer({ min: 0 })
})

/**
 * Generate a list of distinct history states
 */
const historyStatesArb = (minLength: number, maxLength: number): fc.Arbitrary<HistoryState[]> =>
  fc.array(historyStateArb, { minLength, maxLength })

// ============ Tests ============

describe('HistoryManager Property-Based Tests', () => {
  let historyManager: HistoryManager

  beforeEach(() => {
    historyManager = new HistoryManager()
  })

  /**
   * **Feature: diy-enhancement, Property 10: History Stack Growth on Edit**
   * **Validates: Requirements 8.1**
   * 
   * *For any* edit operation (add, delete, move, modify component), 
   * the history stack size should increase by one after the operation.
   */
  describe('Property 10: History Stack Growth on Edit', () => {
    it('should increase undo stack size by 1 after each push operation', () => {
      fc.assert(
        fc.property(historyStateArb, (state) => {
          // Create a fresh manager for each test case
          const manager = new HistoryManager()
          
          const sizeBefore = manager.getUndoStackSize()
          manager.push(state)
          const sizeAfter = manager.getUndoStackSize()
          
          expect(sizeAfter).toBe(sizeBefore + 1)
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should grow stack correctly for multiple consecutive pushes', () => {
      fc.assert(
        fc.property(historyStatesArb(1, 20), (states) => {
          const manager = new HistoryManager()
          
          states.forEach((state, index) => {
            manager.push(state)
            expect(manager.getUndoStackSize()).toBe(index + 1)
          })
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should respect max history limit', () => {
      fc.assert(
        fc.property(
          fc.integer({ min: 5, max: 20 }),
          historyStatesArb(1, 50),
          (maxHistory, states) => {
            const manager = new HistoryManager(maxHistory)
            
            states.forEach(state => {
              manager.push(state)
            })
            
            // Stack size should never exceed maxHistory
            expect(manager.getUndoStackSize()).toBeLessThanOrEqual(maxHistory)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })
  })

  /**
   * **Feature: diy-enhancement, Property 11: Undo Restores Previous State**
   * **Validates: Requirements 8.2**
   * 
   * *For any* non-empty history stack, performing undo should restore 
   * the component list to its previous state before the last operation.
   */
  describe('Property 11: Undo Restores Previous State', () => {
    it('should restore previous state after undo', () => {
      fc.assert(
        fc.property(
          historyStateArb,
          historyStateArb,
          (state1, state2) => {
            const manager = new HistoryManager()
            
            // Push two states
            manager.push(state1)
            manager.push(state2)
            
            // Undo should return state1
            const restoredState = manager.undo()
            
            expect(restoredState).not.toBeNull()
            expect(restoredState?.components).toEqual(state1.components)
            expect(restoredState?.pageSettings).toEqual(state1.pageSettings)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should restore states in correct order for multiple undos', () => {
      fc.assert(
        fc.property(historyStatesArb(3, 10), (states) => {
          const manager = new HistoryManager()
          
          // Push all states
          states.forEach(state => manager.push(state))
          
          // Undo and verify each state is restored in reverse order
          for (let i = states.length - 2; i >= 0; i--) {
            const restoredState = manager.undo()
            expect(restoredState).not.toBeNull()
            expect(restoredState?.components).toEqual(states[i].components)
            expect(restoredState?.pageSettings).toEqual(states[i].pageSettings)
          }
          
          return true
        }),
        { numRuns: 100 }
      )
    })
  })

  /**
   * **Feature: diy-enhancement, Property 12: Redo Restores Next State**
   * **Validates: Requirements 8.3**
   * 
   * *For any* state where undo has been performed, performing redo 
   * should restore the component list to the state before the undo.
   */
  describe('Property 12: Redo Restores Next State', () => {
    it('should restore next state after redo', () => {
      fc.assert(
        fc.property(
          historyStateArb,
          historyStateArb,
          (state1, state2) => {
            const manager = new HistoryManager()
            
            // Push two states
            manager.push(state1)
            manager.push(state2)
            
            // Undo
            manager.undo()
            
            // Redo should return state2
            const restoredState = manager.redo()
            
            expect(restoredState).not.toBeNull()
            expect(restoredState?.components).toEqual(state2.components)
            expect(restoredState?.pageSettings).toEqual(state2.pageSettings)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should restore states in correct order for multiple redos', () => {
      fc.assert(
        fc.property(historyStatesArb(3, 10), (states) => {
          const manager = new HistoryManager()
          
          // Push all states
          states.forEach(state => manager.push(state))
          
          // Undo all (except first)
          const undoCount = states.length - 1
          for (let i = 0; i < undoCount; i++) {
            manager.undo()
          }
          
          // Redo and verify each state is restored in order
          for (let i = 1; i < states.length; i++) {
            const restoredState = manager.redo()
            expect(restoredState).not.toBeNull()
            expect(restoredState?.components).toEqual(states[i].components)
            expect(restoredState?.pageSettings).toEqual(states[i].pageSettings)
          }
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should support undo-redo-undo-redo cycles', () => {
      fc.assert(
        fc.property(
          historyStateArb,
          historyStateArb,
          fc.integer({ min: 1, max: 5 }),
          (state1, state2, cycles) => {
            const manager = new HistoryManager()
            
            manager.push(state1)
            manager.push(state2)
            
            for (let i = 0; i < cycles; i++) {
              // Undo
              const undoResult = manager.undo()
              expect(undoResult?.components).toEqual(state1.components)
              
              // Redo
              const redoResult = manager.redo()
              expect(redoResult?.components).toEqual(state2.components)
            }
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })
  })

  /**
   * **Feature: diy-enhancement, Property 13: Empty Undo Stack Disables Undo**
   * **Validates: Requirements 8.4**
   * 
   * *For any* history manager with an empty undo stack, canUndo() should return false.
   */
  describe('Property 13: Empty Undo Stack Disables Undo', () => {
    it('should return false for canUndo when stack is empty', () => {
      const manager = new HistoryManager()
      expect(manager.canUndo()).toBe(false)
    })

    it('should return false for canUndo when only one state exists', () => {
      fc.assert(
        fc.property(historyStateArb, (state) => {
          const manager = new HistoryManager()
          manager.push(state)
          
          // With only one state, we can't undo (nothing to go back to)
          expect(manager.canUndo()).toBe(false)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should return true for canUndo when at least two states exist', () => {
      fc.assert(
        fc.property(historyStatesArb(2, 10), (states) => {
          const manager = new HistoryManager()
          
          states.forEach(state => manager.push(state))
          
          expect(manager.canUndo()).toBe(true)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should return null when undo is called on empty stack', () => {
      const manager = new HistoryManager()
      expect(manager.undo()).toBeNull()
    })

    it('should disable undo after all undos are exhausted', () => {
      fc.assert(
        fc.property(historyStatesArb(2, 5), (states) => {
          const manager = new HistoryManager()
          
          states.forEach(state => manager.push(state))
          
          // Undo until we can't anymore
          while (manager.canUndo()) {
            manager.undo()
          }
          
          expect(manager.canUndo()).toBe(false)
          expect(manager.undo()).toBeNull()
          
          return true
        }),
        { numRuns: 100 }
      )
    })
  })

  /**
   * **Feature: diy-enhancement, Property 14: Empty Redo Stack Disables Redo**
   * **Validates: Requirements 8.5**
   * 
   * *For any* history manager with an empty redo stack, canRedo() should return false.
   */
  describe('Property 14: Empty Redo Stack Disables Redo', () => {
    it('should return false for canRedo when redo stack is empty', () => {
      const manager = new HistoryManager()
      expect(manager.canRedo()).toBe(false)
    })

    it('should return false for canRedo after push without undo', () => {
      fc.assert(
        fc.property(historyStatesArb(1, 10), (states) => {
          const manager = new HistoryManager()
          
          states.forEach(state => manager.push(state))
          
          // No undo performed, so redo should be disabled
          expect(manager.canRedo()).toBe(false)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should return true for canRedo after undo', () => {
      fc.assert(
        fc.property(historyStatesArb(2, 10), (states) => {
          const manager = new HistoryManager()
          
          states.forEach(state => manager.push(state))
          manager.undo()
          
          expect(manager.canRedo()).toBe(true)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should return null when redo is called on empty redo stack', () => {
      fc.assert(
        fc.property(historyStatesArb(1, 5), (states) => {
          const manager = new HistoryManager()
          
          states.forEach(state => manager.push(state))
          
          // No undo, so redo should return null
          expect(manager.redo()).toBeNull()
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should disable redo after all redos are exhausted', () => {
      fc.assert(
        fc.property(historyStatesArb(3, 5), (states) => {
          const manager = new HistoryManager()
          
          states.forEach(state => manager.push(state))
          
          // Undo twice
          manager.undo()
          manager.undo()
          
          // Redo until we can't anymore
          while (manager.canRedo()) {
            manager.redo()
          }
          
          expect(manager.canRedo()).toBe(false)
          expect(manager.redo()).toBeNull()
          
          return true
        }),
        { numRuns: 100 }
      )
    })
  })

  /**
   * **Feature: diy-enhancement, Property 15: New Operation Clears Redo Stack**
   * **Validates: Requirements 8.6**
   * 
   * *For any* state where undo has been performed (redo stack is non-empty), 
   * performing a new edit operation should clear the redo stack.
   */
  describe('Property 15: New Operation Clears Redo Stack', () => {
    it('should clear redo stack when new operation is performed after undo', () => {
      fc.assert(
        fc.property(
          historyStateArb,
          historyStateArb,
          historyStateArb,
          (state1, state2, state3) => {
            const manager = new HistoryManager()
            
            // Push two states
            manager.push(state1)
            manager.push(state2)
            
            // Undo - now redo stack has state2
            manager.undo()
            expect(manager.canRedo()).toBe(true)
            expect(manager.getRedoStackSize()).toBe(1)
            
            // Push new state - should clear redo stack
            manager.push(state3)
            expect(manager.canRedo()).toBe(false)
            expect(manager.getRedoStackSize()).toBe(0)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should clear entire redo stack regardless of size', () => {
      fc.assert(
        fc.property(
          historyStatesArb(4, 10),
          historyStateArb,
          fc.integer({ min: 1, max: 3 }),
          (states, newState, undoCount) => {
            const manager = new HistoryManager()
            
            // Push all states
            states.forEach(state => manager.push(state))
            
            // Undo multiple times
            const actualUndoCount = Math.min(undoCount, states.length - 1)
            for (let i = 0; i < actualUndoCount; i++) {
              manager.undo()
            }
            
            expect(manager.getRedoStackSize()).toBe(actualUndoCount)
            
            // Push new state - should clear all redo stack
            manager.push(newState)
            expect(manager.getRedoStackSize()).toBe(0)
            expect(manager.canRedo()).toBe(false)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should not affect undo stack when clearing redo stack', () => {
      fc.assert(
        fc.property(
          historyStateArb,
          historyStateArb,
          historyStateArb,
          (state1, state2, state3) => {
            const manager = new HistoryManager()
            
            manager.push(state1)
            manager.push(state2)
            manager.undo()
            
            const undoSizeBefore = manager.getUndoStackSize()
            
            manager.push(state3)
            
            // Undo stack should have grown by 1
            expect(manager.getUndoStackSize()).toBe(undoSizeBefore + 1)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })
  })

  /**
   * Additional tests for clear() method
   */
  describe('Clear Method', () => {
    it('should clear both undo and redo stacks', () => {
      fc.assert(
        fc.property(historyStatesArb(2, 10), (states) => {
          const manager = new HistoryManager()
          
          states.forEach(state => manager.push(state))
          manager.undo()
          
          expect(manager.getUndoStackSize()).toBeGreaterThan(0)
          expect(manager.getRedoStackSize()).toBeGreaterThan(0)
          
          manager.clear()
          
          expect(manager.getUndoStackSize()).toBe(0)
          expect(manager.getRedoStackSize()).toBe(0)
          expect(manager.canUndo()).toBe(false)
          expect(manager.canRedo()).toBe(false)
          
          return true
        }),
        { numRuns: 100 }
      )
    })
  })

  /**
   * Additional tests for getCurrentState() method
   */
  describe('Get Current State', () => {
    it('should return null when stack is empty', () => {
      const manager = new HistoryManager()
      expect(manager.getCurrentState()).toBeNull()
    })

    it('should return the most recent state', () => {
      fc.assert(
        fc.property(historyStatesArb(1, 10), (states) => {
          const manager = new HistoryManager()
          
          states.forEach(state => manager.push(state))
          
          const currentState = manager.getCurrentState()
          const lastState = states[states.length - 1]
          
          expect(currentState).not.toBeNull()
          expect(currentState?.components).toEqual(lastState.components)
          expect(currentState?.pageSettings).toEqual(lastState.pageSettings)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should return a deep copy (not reference)', () => {
      fc.assert(
        fc.property(historyStateArb, (state) => {
          const manager = new HistoryManager()
          manager.push(state)
          
          const currentState1 = manager.getCurrentState()
          const currentState2 = manager.getCurrentState()
          
          // Should be equal but not the same reference
          expect(currentState1).toEqual(currentState2)
          expect(currentState1).not.toBe(currentState2)
          
          return true
        }),
        { numRuns: 100 }
      )
    })
  })
})
