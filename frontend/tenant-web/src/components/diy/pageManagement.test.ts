/**
 * 页面管理属性测试
 * Property-Based Testing for Page Management
 * 
 * **Feature: diy-enhancement, Properties 4-7: Page Management Properties**
 * **Validates: Requirements 6.2-6.5**
 */

import { describe, it, expect } from 'vitest'
import * as fc from 'fast-check'
import type {
  DiyPageConfig,
  DIYComponent,
  PageSettings,
  FooterConfig,
  ComponentType
} from './components/types'
import { configsAreEquivalent, cloneConfig, createEmptyConfig } from './serialization'

// ============ Types ============

/**
 * Page type enum
 */
type PageType = 'home' | 'category' | 'user_center' | 'custom'

/**
 * DiyPage represents a DIY page
 */
interface DiyPage {
  id: string
  name: string
  type: PageType
  config: DiyPageConfig
  isPublished: boolean
  isHome: boolean
  createdAt: Date
  updatedAt: Date
}

/**
 * PageStore simulates the backend page storage
 */
class PageStore {
  private pages: Map<string, DiyPage> = new Map()
  private idCounter: number = 0

  /**
   * Generate a unique page ID
   */
  private generateId(): string {
    this.idCounter++
    return `page-${Date.now()}-${this.idCounter}-${Math.random().toString(36).substr(2, 9)}`
  }


  /**
   * Create a new page
   * Requirements: 6.3 - Generate unique page ID
   */
  createPage(name: string, type: PageType = 'custom', config?: DiyPageConfig): DiyPage {
    const page: DiyPage = {
      id: this.generateId(),
      name,
      type,
      config: config ? cloneConfig(config) : createEmptyConfig(),
      isPublished: false,
      isHome: false,
      createdAt: new Date(),
      updatedAt: new Date()
    }
    this.pages.set(page.id, page)
    return page
  }

  /**
   * Get a page by ID
   * Requirements: 6.2 - Load page configuration
   */
  getPage(id: string): DiyPage | null {
    const page = this.pages.get(id)
    return page ? { ...page, config: cloneConfig(page.config) } : null
  }

  /**
   * Delete a page
   * Requirements: 6.4 - Delete custom pages (system pages cannot be deleted)
   */
  deletePage(id: string): boolean {
    const page = this.pages.get(id)
    if (!page) return false
    
    // Cannot delete home page
    if (page.isHome) return false
    
    // Cannot delete system pages (category, user_center)
    if (page.type === 'category' || page.type === 'user_center') return false
    
    return this.pages.delete(id)
  }

  /**
   * Copy a page
   * Requirements: 6.5 - Create page copy with equivalent configuration
   */
  copyPage(id: string): DiyPage | null {
    const original = this.pages.get(id)
    if (!original) return null

    const copy: DiyPage = {
      id: this.generateId(),
      name: `${original.name} (副本)`,
      type: 'custom', // Copied pages are always custom
      config: cloneConfig(original.config),
      isPublished: false, // Copies start as draft
      isHome: false, // Copies are never home
      createdAt: new Date(),
      updatedAt: new Date()
    }
    this.pages.set(copy.id, copy)
    return copy
  }

  /**
   * List all pages
   */
  listPages(): DiyPage[] {
    return Array.from(this.pages.values())
  }

  /**
   * Check if page exists
   */
  hasPage(id: string): boolean {
    return this.pages.has(id)
  }

  /**
   * Get page count
   */
  getPageCount(): number {
    return this.pages.size
  }

  /**
   * Clear all pages
   */
  clear(): void {
    this.pages.clear()
    this.idCounter = 0
  }
}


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
 * Generate a hex color string
 */
const hexColorArb: fc.Arbitrary<string> = fc.tuple(
  fc.integer({ min: 0, max: 255 }),
  fc.integer({ min: 0, max: 255 }),
  fc.integer({ min: 0, max: 255 })
).map(([r, g, b]) => `#${r.toString(16).padStart(2, '0')}${g.toString(16).padStart(2, '0')}${b.toString(16).padStart(2, '0')}`)

/**
 * Generate base component props
 */
const basePropsArb = fc.record({
  marginTop: fc.integer({ min: 0, max: 100 }),
  marginBottom: fc.integer({ min: 0, max: 100 }),
  marginLeft: fc.integer({ min: 0, max: 100 }),
  marginRight: fc.integer({ min: 0, max: 100 }),
  backgroundColor: fc.oneof(hexColorArb, fc.constant('')),
  backgroundImage: fc.string({ maxLength: 200 })
})

/**
 * Generate a valid DIY component
 */
const diyComponentArb: fc.Arbitrary<DIYComponent> = fc.record({
  id: fc.uuid(),
  type: componentTypeArb,
  name: fc.string({ minLength: 1, maxLength: 50 }),
  props: basePropsArb,
  isHidden: fc.boolean()
})

/**
 * Generate valid page settings
 */
const pageSettingsArb: fc.Arbitrary<PageSettings> = fc.record({
  title: fc.string({ minLength: 0, maxLength: 100 }),
  backgroundColor: fc.oneof(hexColorArb, fc.constant('#f5f5f5')),
  backgroundImage: fc.string({ maxLength: 200 }),
  backgroundMode: fc.constantFrom('cover', 'contain', 'repeat')
})

/**
 * Generate a valid footer item
 */
const footerItemArb = fc.record({
  icon: fc.string({ minLength: 1, maxLength: 30 }),
  activeIcon: fc.string({ minLength: 1, maxLength: 30 }),
  text: fc.string({ minLength: 1, maxLength: 20 }),
  link: fc.string({ minLength: 1, maxLength: 100 })
})

/**
 * Generate valid footer config
 */
const footerConfigArb: fc.Arbitrary<FooterConfig> = fc.record({
  enabled: fc.boolean(),
  style: fc.constantFrom('default', 'custom'),
  backgroundColor: fc.oneof(hexColorArb, fc.constant('#ffffff')),
  activeColor: fc.oneof(hexColorArb, fc.constant('#e93323')),
  inactiveColor: fc.oneof(hexColorArb, fc.constant('#999999')),
  items: fc.array(footerItemArb, { minLength: 1, maxLength: 5 })
})

/**
 * Generate a valid page config
 */
const diyPageConfigArb: fc.Arbitrary<DiyPageConfig> = fc.record({
  page: pageSettingsArb,
  components: fc.array(diyComponentArb, { minLength: 0, maxLength: 20 }),
  footer: footerConfigArb
})

/**
 * Generate a valid page type
 */
const pageTypeArb: fc.Arbitrary<PageType> = fc.constantFrom('home', 'category', 'user_center', 'custom')

/**
 * Generate a valid page name
 */
const pageNameArb: fc.Arbitrary<string> = fc.string({ minLength: 1, maxLength: 100 })


// ============ Tests ============

describe('Page Management Property-Based Tests', () => {
  /**
   * **Feature: diy-enhancement, Property 4: Page Loading Returns Valid Configuration**
   * **Validates: Requirements 6.2**
   * 
   * *For any* valid page ID, loading the page should return a configuration object 
   * containing page settings and a components array.
   */
  describe('Property 4: Page Loading Returns Valid Configuration', () => {
    it('should return valid configuration for any created page', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          const createdPage = store.createPage(name, 'custom', config)
          
          // Load the page
          const loadedPage = store.getPage(createdPage.id)
          
          // Page should exist
          expect(loadedPage).not.toBeNull()
          
          // Config should have required structure
          expect(loadedPage!.config).toBeDefined()
          expect(loadedPage!.config.page).toBeDefined()
          expect(loadedPage!.config.components).toBeDefined()
          expect(Array.isArray(loadedPage!.config.components)).toBe(true)
          expect(loadedPage!.config.footer).toBeDefined()
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should return null for non-existent page ID', () => {
      const store = new PageStore()
      const loadedPage = store.getPage('non-existent-id')
      expect(loadedPage).toBeNull()
    })

    it('should return equivalent configuration to what was saved', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          const createdPage = store.createPage(name, 'custom', config)
          
          // Load the page
          const loadedPage = store.getPage(createdPage.id)
          
          // Config should be equivalent
          expect(configsAreEquivalent(loadedPage!.config, config)).toBe(true)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should return independent copy (not reference)', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          const createdPage = store.createPage(name, 'custom', config)
          
          // Load the page twice
          const loadedPage1 = store.getPage(createdPage.id)
          const loadedPage2 = store.getPage(createdPage.id)
          
          // Should be equivalent but not same reference
          expect(configsAreEquivalent(loadedPage1!.config, loadedPage2!.config)).toBe(true)
          expect(loadedPage1!.config).not.toBe(loadedPage2!.config)
          
          return true
        }),
        { numRuns: 100 }
      )
    })
  })


  /**
   * **Feature: diy-enhancement, Property 5: Page Creation Generates Unique ID**
   * **Validates: Requirements 6.3**
   * 
   * *For any* new page creation request, the created page should have a unique ID 
   * that does not exist in the current page list.
   */
  describe('Property 5: Page Creation Generates Unique ID', () => {
    it('should generate unique ID for each created page', () => {
      fc.assert(
        fc.property(
          fc.array(pageNameArb, { minLength: 2, maxLength: 50 }),
          (names) => {
            const store = new PageStore()
            const ids = new Set<string>()
            
            for (const name of names) {
              const page = store.createPage(name)
              
              // ID should not already exist
              expect(ids.has(page.id)).toBe(false)
              
              // ID should be non-empty
              expect(page.id.length).toBeGreaterThan(0)
              
              ids.add(page.id)
            }
            
            // All IDs should be unique
            expect(ids.size).toBe(names.length)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should generate unique ID even with same name and config', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          
          // Create multiple pages with same name and config
          const page1 = store.createPage(name, 'custom', config)
          const page2 = store.createPage(name, 'custom', config)
          const page3 = store.createPage(name, 'custom', config)
          
          // All IDs should be unique
          expect(page1.id).not.toBe(page2.id)
          expect(page2.id).not.toBe(page3.id)
          expect(page1.id).not.toBe(page3.id)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should create page with correct metadata', () => {
      fc.assert(
        fc.property(pageNameArb, pageTypeArb, diyPageConfigArb, (name, type, config) => {
          const store = new PageStore()
          const page = store.createPage(name, type, config)
          
          // Metadata should be correct
          expect(page.name).toBe(name)
          expect(page.type).toBe(type)
          expect(page.isPublished).toBe(false) // New pages start as draft
          expect(page.isHome).toBe(false) // New pages are not home by default
          expect(page.createdAt).toBeInstanceOf(Date)
          expect(page.updatedAt).toBeInstanceOf(Date)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should increment page count after creation', () => {
      fc.assert(
        fc.property(
          fc.array(pageNameArb, { minLength: 1, maxLength: 20 }),
          (names) => {
            const store = new PageStore()
            
            for (let i = 0; i < names.length; i++) {
              const countBefore = store.getPageCount()
              store.createPage(names[i])
              const countAfter = store.getPageCount()
              
              expect(countAfter).toBe(countBefore + 1)
            }
            
            expect(store.getPageCount()).toBe(names.length)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })
  })


  /**
   * **Feature: diy-enhancement, Property 6: Page Deletion Removes Page**
   * **Validates: Requirements 6.4**
   * 
   * *For any* deletable page (non-system page), deleting the page should result 
   * in the page no longer appearing in the page list.
   */
  describe('Property 6: Page Deletion Removes Page', () => {
    it('should remove custom page after deletion', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          const page = store.createPage(name, 'custom', config)
          
          // Page should exist
          expect(store.hasPage(page.id)).toBe(true)
          
          // Delete the page
          const deleted = store.deletePage(page.id)
          
          // Deletion should succeed
          expect(deleted).toBe(true)
          
          // Page should no longer exist
          expect(store.hasPage(page.id)).toBe(false)
          expect(store.getPage(page.id)).toBeNull()
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should decrement page count after deletion', () => {
      fc.assert(
        fc.property(
          fc.array(pageNameArb, { minLength: 2, maxLength: 10 }),
          (names) => {
            const store = new PageStore()
            const pages = names.map(name => store.createPage(name, 'custom'))
            
            const initialCount = store.getPageCount()
            
            // Delete each page
            for (let i = 0; i < pages.length; i++) {
              const countBefore = store.getPageCount()
              store.deletePage(pages[i].id)
              const countAfter = store.getPageCount()
              
              expect(countAfter).toBe(countBefore - 1)
            }
            
            expect(store.getPageCount()).toBe(0)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should not delete system pages (category, user_center)', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          
          // Create system pages
          const categoryPage = store.createPage(name, 'category', config)
          const userCenterPage = store.createPage(name, 'user_center', config)
          
          // Try to delete system pages
          const deletedCategory = store.deletePage(categoryPage.id)
          const deletedUserCenter = store.deletePage(userCenterPage.id)
          
          // Deletion should fail
          expect(deletedCategory).toBe(false)
          expect(deletedUserCenter).toBe(false)
          
          // Pages should still exist
          expect(store.hasPage(categoryPage.id)).toBe(true)
          expect(store.hasPage(userCenterPage.id)).toBe(true)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should return false for non-existent page', () => {
      const store = new PageStore()
      const deleted = store.deletePage('non-existent-id')
      expect(deleted).toBe(false)
    })

    it('should not affect other pages when deleting one', () => {
      fc.assert(
        fc.property(
          fc.array(pageNameArb, { minLength: 3, maxLength: 10 }),
          (names) => {
            const store = new PageStore()
            const pages = names.map(name => store.createPage(name, 'custom'))
            
            // Delete the middle page
            const middleIndex = Math.floor(pages.length / 2)
            const pageToDelete = pages[middleIndex]
            store.deletePage(pageToDelete.id)
            
            // Other pages should still exist
            for (let i = 0; i < pages.length; i++) {
              if (i !== middleIndex) {
                expect(store.hasPage(pages[i].id)).toBe(true)
                const loadedPage = store.getPage(pages[i].id)
                expect(loadedPage).not.toBeNull()
                expect(loadedPage!.name).toBe(pages[i].name)
              }
            }
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })
  })


  /**
   * **Feature: diy-enhancement, Property 7: Page Copy Creates Equivalent Configuration**
   * **Validates: Requirements 6.5**
   * 
   * *For any* existing page, copying the page should create a new page with a 
   * different ID but equivalent configuration (same components and settings).
   */
  describe('Property 7: Page Copy Creates Equivalent Configuration', () => {
    it('should create copy with equivalent configuration', () => {
      fc.assert(
        fc.property(pageNameArb, pageTypeArb, diyPageConfigArb, (name, type, config) => {
          const store = new PageStore()
          const original = store.createPage(name, type, config)
          
          // Copy the page
          const copy = store.copyPage(original.id)
          
          // Copy should exist
          expect(copy).not.toBeNull()
          
          // Config should be equivalent
          expect(configsAreEquivalent(copy!.config, original.config)).toBe(true)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should create copy with different ID', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          const original = store.createPage(name, 'custom', config)
          
          // Copy the page
          const copy = store.copyPage(original.id)
          
          // IDs should be different
          expect(copy!.id).not.toBe(original.id)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should create copy as custom type', () => {
      fc.assert(
        fc.property(pageNameArb, pageTypeArb, diyPageConfigArb, (name, type, config) => {
          const store = new PageStore()
          const original = store.createPage(name, type, config)
          
          // Copy the page
          const copy = store.copyPage(original.id)
          
          // Copy should always be custom type
          expect(copy!.type).toBe('custom')
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should create copy as draft (not published)', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          const original = store.createPage(name, 'custom', config)
          
          // Copy the page
          const copy = store.copyPage(original.id)
          
          // Copy should be draft
          expect(copy!.isPublished).toBe(false)
          expect(copy!.isHome).toBe(false)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should create copy with modified name', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          const original = store.createPage(name, 'custom', config)
          
          // Copy the page
          const copy = store.copyPage(original.id)
          
          // Copy name should include "(副本)"
          expect(copy!.name).toContain('(副本)')
          expect(copy!.name).toContain(original.name)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should create independent copy (not reference)', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          const original = store.createPage(name, 'custom', config)
          
          // Copy the page
          const copy = store.copyPage(original.id)
          
          // Config should be equivalent but not same reference
          expect(configsAreEquivalent(copy!.config, original.config)).toBe(true)
          expect(copy!.config).not.toBe(original.config)
          expect(copy!.config.page).not.toBe(original.config.page)
          expect(copy!.config.components).not.toBe(original.config.components)
          expect(copy!.config.footer).not.toBe(original.config.footer)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should increment page count after copy', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          const original = store.createPage(name, 'custom', config)
          
          const countBefore = store.getPageCount()
          store.copyPage(original.id)
          const countAfter = store.getPageCount()
          
          expect(countAfter).toBe(countBefore + 1)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should return null for non-existent page', () => {
      const store = new PageStore()
      const copy = store.copyPage('non-existent-id')
      expect(copy).toBeNull()
    })

    it('should preserve all components in copy', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          const original = store.createPage(name, 'custom', config)
          
          // Copy the page
          const copy = store.copyPage(original.id)
          
          // Component count should match
          expect(copy!.config.components.length).toBe(original.config.components.length)
          
          // Each component should match
          for (let i = 0; i < original.config.components.length; i++) {
            expect(copy!.config.components[i].id).toBe(original.config.components[i].id)
            expect(copy!.config.components[i].type).toBe(original.config.components[i].type)
            expect(copy!.config.components[i].name).toBe(original.config.components[i].name)
            expect(copy!.config.components[i].isHidden).toBe(original.config.components[i].isHidden)
          }
          
          return true
        }),
        { numRuns: 100 }
      )
    })
  })


  /**
   * Edge cases
   */
  describe('Edge Cases', () => {
    it('should handle empty component list', () => {
      const store = new PageStore()
      const emptyConfig = createEmptyConfig()
      const page = store.createPage('Empty Page', 'custom', emptyConfig)
      
      const loadedPage = store.getPage(page.id)
      expect(loadedPage!.config.components.length).toBe(0)
      
      const copy = store.copyPage(page.id)
      expect(copy!.config.components.length).toBe(0)
    })

    it('should handle page with many components', () => {
      fc.assert(
        fc.property(
          fc.array(diyComponentArb, { minLength: 50, maxLength: 100 }),
          (components) => {
            const store = new PageStore()
            const config: DiyPageConfig = {
              page: { title: 'Test', backgroundColor: '#fff', backgroundImage: '', backgroundMode: 'cover' },
              components,
              footer: createEmptyConfig().footer
            }
            
            const page = store.createPage('Large Page', 'custom', config)
            
            const loadedPage = store.getPage(page.id)
            expect(loadedPage!.config.components.length).toBe(components.length)
            
            const copy = store.copyPage(page.id)
            expect(copy!.config.components.length).toBe(components.length)
            
            return true
          }
        ),
        { numRuns: 10 }
      )
    })

    it('should handle multiple copies of same page', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          const original = store.createPage(name, 'custom', config)
          
          // Create multiple copies
          const copies = []
          for (let i = 0; i < 5; i++) {
            const copy = store.copyPage(original.id)
            copies.push(copy!)
          }
          
          // All copies should have unique IDs
          const ids = new Set(copies.map(c => c.id))
          expect(ids.size).toBe(5)
          
          // All copies should have equivalent config
          for (const copy of copies) {
            expect(configsAreEquivalent(copy.config, original.config)).toBe(true)
          }
          
          return true
        }),
        { numRuns: 50 }
      )
    })

    it('should handle copy of copy', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          const original = store.createPage(name, 'custom', config)
          
          // Copy the page
          const copy1 = store.copyPage(original.id)
          
          // Copy the copy
          const copy2 = store.copyPage(copy1!.id)
          
          // All should have equivalent config
          expect(configsAreEquivalent(copy1!.config, original.config)).toBe(true)
          expect(configsAreEquivalent(copy2!.config, original.config)).toBe(true)
          expect(configsAreEquivalent(copy2!.config, copy1!.config)).toBe(true)
          
          // All should have unique IDs
          expect(original.id).not.toBe(copy1!.id)
          expect(copy1!.id).not.toBe(copy2!.id)
          expect(original.id).not.toBe(copy2!.id)
          
          return true
        }),
        { numRuns: 100 }
      )
    })
  })
})
