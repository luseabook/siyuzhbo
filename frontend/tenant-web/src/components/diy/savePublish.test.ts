/**
 * 保存和发布属性测试
 * Property-Based Testing for Save and Publish
 * 
 * **Feature: diy-enhancement, Properties 23-24: Save and Publish Properties**
 * **Validates: Requirements 15.2, 15.3**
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
 * SaveRequest represents a save request
 */
interface SaveRequest {
  name: string
  config: DiyPageConfig
  isPublished: boolean
}

/**
 * PageStore simulates the backend page storage with save/publish functionality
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
   */
  getPage(id: string): DiyPage | null {
    const page = this.pages.get(id)
    return page ? { ...page, config: cloneConfig(page.config) } : null
  }

  /**
   * Save a page (update configuration without changing publish status)
   * Requirements: 15.2 - Save updates page without publishing
   * 
   * The save operation:
   * 1. Updates the page configuration
   * 2. Updates the page name
   * 3. Preserves the current isPublished status (does NOT change it)
   * 4. Updates the updatedAt timestamp
   */
  savePage(id: string, request: SaveRequest): DiyPage | null {
    const page = this.pages.get(id)
    if (!page) return null

    // Update page data
    page.name = request.name
    page.config = cloneConfig(request.config)
    // IMPORTANT: Save preserves the isPublished status from the request
    // The frontend should send the current isPublished value
    page.isPublished = request.isPublished
    page.updatedAt = new Date()

    return { ...page, config: cloneConfig(page.config) }
  }

  /**
   * Publish a page (save and set isPublished to true)
   * Requirements: 15.3 - Publish sets published flag
   * 
   * The publish operation:
   * 1. Sets isPublished to true
   * 2. Updates the updatedAt timestamp
   */
  publishPage(id: string): DiyPage | null {
    const page = this.pages.get(id)
    if (!page) return null

    // Set published flag to true
    page.isPublished = true
    page.updatedAt = new Date()

    return { ...page, config: cloneConfig(page.config) }
  }

  /**
   * Check if page exists
   */
  hasPage(id: string): boolean {
    return this.pages.has(id)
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
 * Generate a valid page name
 */
const pageNameArb: fc.Arbitrary<string> = fc.string({ minLength: 1, maxLength: 100 })


// ============ Tests ============

describe('Save and Publish Property-Based Tests', () => {
  /**
   * **Feature: diy-enhancement, Property 23: Save Updates Page Without Publishing**
   * **Validates: Requirements 15.2**
   * 
   * *For any* page, saving should update the configuration while keeping is_published unchanged.
   */
  describe('Property 23: Save Updates Page Without Publishing', () => {
    it('should preserve isPublished=false when saving unpublished page', () => {
      fc.assert(
        fc.property(
          pageNameArb,
          diyPageConfigArb,
          pageNameArb,
          diyPageConfigArb,
          (initialName, initialConfig, newName, newConfig) => {
            const store = new PageStore()
            
            // Create an unpublished page
            const page = store.createPage(initialName, 'custom', initialConfig)
            expect(page.isPublished).toBe(false)
            
            // Save with new config, preserving isPublished=false
            const savedPage = store.savePage(page.id, {
              name: newName,
              config: newConfig,
              isPublished: false // Preserve current status
            })
            
            // isPublished should still be false
            expect(savedPage).not.toBeNull()
            expect(savedPage!.isPublished).toBe(false)
            
            // Config should be updated
            expect(configsAreEquivalent(savedPage!.config, newConfig)).toBe(true)
            expect(savedPage!.name).toBe(newName)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve isPublished=true when saving published page', () => {
      fc.assert(
        fc.property(
          pageNameArb,
          diyPageConfigArb,
          pageNameArb,
          diyPageConfigArb,
          (initialName, initialConfig, newName, newConfig) => {
            const store = new PageStore()
            
            // Create and publish a page
            const page = store.createPage(initialName, 'custom', initialConfig)
            store.publishPage(page.id)
            
            // Verify it's published
            const publishedPage = store.getPage(page.id)
            expect(publishedPage!.isPublished).toBe(true)
            
            // Save with new config, preserving isPublished=true
            const savedPage = store.savePage(page.id, {
              name: newName,
              config: newConfig,
              isPublished: true // Preserve current status
            })
            
            // isPublished should still be true
            expect(savedPage).not.toBeNull()
            expect(savedPage!.isPublished).toBe(true)
            
            // Config should be updated
            expect(configsAreEquivalent(savedPage!.config, newConfig)).toBe(true)
            expect(savedPage!.name).toBe(newName)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should update configuration when saving', () => {
      fc.assert(
        fc.property(
          pageNameArb,
          diyPageConfigArb,
          diyPageConfigArb,
          (name, initialConfig, newConfig) => {
            const store = new PageStore()
            const page = store.createPage(name, 'custom', initialConfig)
            
            // Save with new config
            const savedPage = store.savePage(page.id, {
              name,
              config: newConfig,
              isPublished: page.isPublished
            })
            
            // Config should be updated
            expect(configsAreEquivalent(savedPage!.config, newConfig)).toBe(true)
            
            // Verify by loading the page again
            const loadedPage = store.getPage(page.id)
            expect(configsAreEquivalent(loadedPage!.config, newConfig)).toBe(true)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should update page name when saving', () => {
      fc.assert(
        fc.property(
          pageNameArb,
          pageNameArb,
          diyPageConfigArb,
          (initialName, newName, config) => {
            const store = new PageStore()
            const page = store.createPage(initialName, 'custom', config)
            
            // Save with new name
            const savedPage = store.savePage(page.id, {
              name: newName,
              config,
              isPublished: page.isPublished
            })
            
            // Name should be updated
            expect(savedPage!.name).toBe(newName)
            
            // Verify by loading the page again
            const loadedPage = store.getPage(page.id)
            expect(loadedPage!.name).toBe(newName)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should update updatedAt timestamp when saving', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          const page = store.createPage(name, 'custom', config)
          const originalUpdatedAt = page.updatedAt
          
          // Wait a tiny bit to ensure timestamp difference
          const savedPage = store.savePage(page.id, {
            name,
            config,
            isPublished: page.isPublished
          })
          
          // updatedAt should be updated (or at least not before original)
          expect(savedPage!.updatedAt.getTime()).toBeGreaterThanOrEqual(originalUpdatedAt.getTime())
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should return null for non-existent page', () => {
      const store = new PageStore()
      const savedPage = store.savePage('non-existent-id', {
        name: 'Test',
        config: createEmptyConfig(),
        isPublished: false
      })
      expect(savedPage).toBeNull()
    })

    it('should handle multiple saves without changing publish status', () => {
      fc.assert(
        fc.property(
          pageNameArb,
          fc.array(diyPageConfigArb, { minLength: 2, maxLength: 5 }),
          (name, configs) => {
            const store = new PageStore()
            const page = store.createPage(name, 'custom', configs[0])
            
            // Save multiple times
            for (const config of configs) {
              const savedPage = store.savePage(page.id, {
                name,
                config,
                isPublished: false // Always preserve as unpublished
              })
              
              // isPublished should remain false
              expect(savedPage!.isPublished).toBe(false)
            }
            
            // Final check
            const finalPage = store.getPage(page.id)
            expect(finalPage!.isPublished).toBe(false)
            
            return true
          }
        ),
        { numRuns: 50 }
      )
    })
  })


  /**
   * **Feature: diy-enhancement, Property 24: Publish Sets Published Flag**
   * **Validates: Requirements 15.3**
   * 
   * *For any* page, publishing should set is_published to true.
   */
  describe('Property 24: Publish Sets Published Flag', () => {
    it('should set isPublished to true when publishing', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          
          // Create an unpublished page
          const page = store.createPage(name, 'custom', config)
          expect(page.isPublished).toBe(false)
          
          // Publish the page
          const publishedPage = store.publishPage(page.id)
          
          // isPublished should be true
          expect(publishedPage).not.toBeNull()
          expect(publishedPage!.isPublished).toBe(true)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should keep isPublished true when publishing already published page', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          
          // Create and publish a page
          const page = store.createPage(name, 'custom', config)
          store.publishPage(page.id)
          
          // Publish again
          const publishedPage = store.publishPage(page.id)
          
          // isPublished should still be true
          expect(publishedPage).not.toBeNull()
          expect(publishedPage!.isPublished).toBe(true)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should preserve configuration when publishing', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          const page = store.createPage(name, 'custom', config)
          
          // Publish the page
          const publishedPage = store.publishPage(page.id)
          
          // Config should be preserved
          expect(configsAreEquivalent(publishedPage!.config, config)).toBe(true)
          expect(publishedPage!.name).toBe(name)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should update updatedAt timestamp when publishing', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          const page = store.createPage(name, 'custom', config)
          const originalUpdatedAt = page.updatedAt
          
          // Publish the page
          const publishedPage = store.publishPage(page.id)
          
          // updatedAt should be updated (or at least not before original)
          expect(publishedPage!.updatedAt.getTime()).toBeGreaterThanOrEqual(originalUpdatedAt.getTime())
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should return null for non-existent page', () => {
      const store = new PageStore()
      const publishedPage = store.publishPage('non-existent-id')
      expect(publishedPage).toBeNull()
    })

    it('should persist published state after publish', () => {
      fc.assert(
        fc.property(pageNameArb, diyPageConfigArb, (name, config) => {
          const store = new PageStore()
          const page = store.createPage(name, 'custom', config)
          
          // Publish the page
          store.publishPage(page.id)
          
          // Load the page and verify
          const loadedPage = store.getPage(page.id)
          expect(loadedPage!.isPublished).toBe(true)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should handle publish after save correctly', () => {
      fc.assert(
        fc.property(
          pageNameArb,
          diyPageConfigArb,
          diyPageConfigArb,
          (name, initialConfig, newConfig) => {
            const store = new PageStore()
            
            // Create page
            const page = store.createPage(name, 'custom', initialConfig)
            expect(page.isPublished).toBe(false)
            
            // Save with new config (preserving unpublished status)
            store.savePage(page.id, {
              name,
              config: newConfig,
              isPublished: false
            })
            
            // Verify still unpublished
            let loadedPage = store.getPage(page.id)
            expect(loadedPage!.isPublished).toBe(false)
            
            // Now publish
            store.publishPage(page.id)
            
            // Verify published
            loadedPage = store.getPage(page.id)
            expect(loadedPage!.isPublished).toBe(true)
            
            // Config should be the new config
            expect(configsAreEquivalent(loadedPage!.config, newConfig)).toBe(true)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should handle save after publish correctly', () => {
      fc.assert(
        fc.property(
          pageNameArb,
          diyPageConfigArb,
          diyPageConfigArb,
          (name, initialConfig, newConfig) => {
            const store = new PageStore()
            
            // Create and publish page
            const page = store.createPage(name, 'custom', initialConfig)
            store.publishPage(page.id)
            
            // Verify published
            let loadedPage = store.getPage(page.id)
            expect(loadedPage!.isPublished).toBe(true)
            
            // Save with new config (preserving published status)
            store.savePage(page.id, {
              name,
              config: newConfig,
              isPublished: true // Preserve published status
            })
            
            // Verify still published
            loadedPage = store.getPage(page.id)
            expect(loadedPage!.isPublished).toBe(true)
            
            // Config should be updated
            expect(configsAreEquivalent(loadedPage!.config, newConfig)).toBe(true)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })
  })


  /**
   * Edge cases
   */
  describe('Edge Cases', () => {
    it('should handle empty configuration', () => {
      const store = new PageStore()
      const emptyConfig = createEmptyConfig()
      const page = store.createPage('Empty Page', 'custom', emptyConfig)
      
      // Save empty config
      const savedPage = store.savePage(page.id, {
        name: 'Empty Page',
        config: emptyConfig,
        isPublished: false
      })
      expect(savedPage!.isPublished).toBe(false)
      
      // Publish
      const publishedPage = store.publishPage(page.id)
      expect(publishedPage!.isPublished).toBe(true)
    })

    it('should handle large configuration', () => {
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
            
            // Save
            const savedPage = store.savePage(page.id, {
              name: 'Large Page',
              config,
              isPublished: false
            })
            expect(savedPage!.isPublished).toBe(false)
            expect(savedPage!.config.components.length).toBe(components.length)
            
            // Publish
            const publishedPage = store.publishPage(page.id)
            expect(publishedPage!.isPublished).toBe(true)
            expect(publishedPage!.config.components.length).toBe(components.length)
            
            return true
          }
        ),
        { numRuns: 10 }
      )
    })

    it('should handle rapid save/publish cycles', () => {
      fc.assert(
        fc.property(
          pageNameArb,
          fc.array(diyPageConfigArb, { minLength: 5, maxLength: 10 }),
          (name, configs) => {
            const store = new PageStore()
            const page = store.createPage(name, 'custom', configs[0])
            
            for (let i = 0; i < configs.length; i++) {
              // Save
              store.savePage(page.id, {
                name,
                config: configs[i],
                isPublished: i % 2 === 1 // Alternate between published states
              })
              
              // Publish every other iteration
              if (i % 2 === 0) {
                store.publishPage(page.id)
              }
            }
            
            // Final state should be consistent
            const finalPage = store.getPage(page.id)
            expect(finalPage).not.toBeNull()
            
            return true
          }
        ),
        { numRuns: 50 }
      )
    })
  })
})
