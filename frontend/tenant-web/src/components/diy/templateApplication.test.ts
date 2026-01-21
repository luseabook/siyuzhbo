/**
 * 模板应用属性测试
 * Property-Based Testing for Template Application
 * 
 * **Feature: diy-enhancement, Properties 8-9: Template Properties**
 * **Validates: Requirements 7.3, 7.5**
 */

import { describe, it, expect } from 'vitest'
import * as fc from 'fast-check'
import type {
  DiyPageConfig,
  DIYComponent,
  PageSettings,
  FooterConfig,
  FooterItem,
  ComponentType
} from './components/types'
import { configsAreEquivalent, cloneConfig, createEmptyConfig } from './serialization'

// ============ Types ============

/**
 * DiyTemplate represents a DIY template
 */
interface DiyTemplate {
  id: string
  name: string
  category: string
  thumbnail: string
  config: DiyPageConfig
  isSystem: boolean
}

/**
 * DiyPage represents a DIY page
 */
interface DiyPage {
  id: string
  name: string
  type: string
  config: DiyPageConfig
  isPublished: boolean
  isHome: boolean
}

// ============ Template Application Functions ============

/**
 * Apply a template to a page
 * This simulates the backend ApplyTemplate function
 * 
 * @param page The target page
 * @param template The template to apply
 * @returns The updated page with template config applied
 */
function applyTemplate(page: DiyPage, template: DiyTemplate): DiyPage {
  return {
    ...page,
    config: cloneConfig(template.config)
  }
}

/**
 * Save a page as a template
 * This simulates the backend SavePageAsTemplate function
 * 
 * @param page The source page
 * @param name Template name
 * @param category Template category
 * @param thumbnail Template thumbnail
 * @returns The created template
 */
function savePageAsTemplate(
  page: DiyPage,
  name: string,
  category: string,
  thumbnail: string
): DiyTemplate {
  return {
    id: `template-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`,
    name,
    category,
    thumbnail,
    config: cloneConfig(page.config),
    isSystem: false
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
const footerItemArb: fc.Arbitrary<FooterItem> = fc.record({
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
 * Generate a valid template category
 */
const templateCategoryArb: fc.Arbitrary<string> = fc.constantFrom(
  'retail', 'food', 'beauty', 'fashion', 'digital', 'home'
)

/**
 * Generate a valid DIY template
 */
const diyTemplateArb: fc.Arbitrary<DiyTemplate> = fc.record({
  id: fc.uuid(),
  name: fc.string({ minLength: 1, maxLength: 100 }),
  category: templateCategoryArb,
  thumbnail: fc.string({ maxLength: 200 }),
  config: diyPageConfigArb,
  isSystem: fc.boolean()
})

/**
 * Generate a valid DIY page
 */
const diyPageArb: fc.Arbitrary<DiyPage> = fc.record({
  id: fc.uuid(),
  name: fc.string({ minLength: 1, maxLength: 100 }),
  type: fc.constantFrom('home', 'custom'),
  config: diyPageConfigArb,
  isPublished: fc.boolean(),
  isHome: fc.boolean()
})

// ============ Tests ============

describe('Template Application Property-Based Tests', () => {
  /**
   * **Feature: diy-enhancement, Property 8: Template Application Replaces Configuration**
   * **Validates: Requirements 7.3**
   * 
   * *For any* template and any target page, applying the template should result 
   * in the page's configuration being equal to the template's configuration.
   */
  describe('Property 8: Template Application Replaces Configuration', () => {
    it('should replace page config with template config after application', () => {
      fc.assert(
        fc.property(diyPageArb, diyTemplateArb, (page, template) => {
          // Apply template to page
          const updatedPage = applyTemplate(page, template)
          
          // Page config should now be equivalent to template config
          expect(configsAreEquivalent(updatedPage.config, template.config)).toBe(true)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should preserve page metadata (id, name, type) after template application', () => {
      fc.assert(
        fc.property(diyPageArb, diyTemplateArb, (page, template) => {
          const updatedPage = applyTemplate(page, template)
          
          // Page metadata should be preserved
          expect(updatedPage.id).toBe(page.id)
          expect(updatedPage.name).toBe(page.name)
          expect(updatedPage.type).toBe(page.type)
          expect(updatedPage.isPublished).toBe(page.isPublished)
          expect(updatedPage.isHome).toBe(page.isHome)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should completely replace all components', () => {
      fc.assert(
        fc.property(diyPageArb, diyTemplateArb, (page, template) => {
          const updatedPage = applyTemplate(page, template)
          
          // Component count should match template
          expect(updatedPage.config.components.length).toBe(template.config.components.length)
          
          // Each component should match
          for (let i = 0; i < template.config.components.length; i++) {
            expect(updatedPage.config.components[i].id).toBe(template.config.components[i].id)
            expect(updatedPage.config.components[i].type).toBe(template.config.components[i].type)
            expect(updatedPage.config.components[i].name).toBe(template.config.components[i].name)
          }
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should replace page settings', () => {
      fc.assert(
        fc.property(diyPageArb, diyTemplateArb, (page, template) => {
          const updatedPage = applyTemplate(page, template)
          
          // Page settings should match template
          expect(updatedPage.config.page.title).toBe(template.config.page.title)
          expect(updatedPage.config.page.backgroundColor).toBe(template.config.page.backgroundColor)
          expect(updatedPage.config.page.backgroundImage).toBe(template.config.page.backgroundImage)
          expect(updatedPage.config.page.backgroundMode).toBe(template.config.page.backgroundMode)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should replace footer config', () => {
      fc.assert(
        fc.property(diyPageArb, diyTemplateArb, (page, template) => {
          const updatedPage = applyTemplate(page, template)
          
          // Footer config should match template
          expect(updatedPage.config.footer.enabled).toBe(template.config.footer.enabled)
          expect(updatedPage.config.footer.style).toBe(template.config.footer.style)
          expect(updatedPage.config.footer.backgroundColor).toBe(template.config.footer.backgroundColor)
          expect(updatedPage.config.footer.activeColor).toBe(template.config.footer.activeColor)
          expect(updatedPage.config.footer.inactiveColor).toBe(template.config.footer.inactiveColor)
          expect(updatedPage.config.footer.items.length).toBe(template.config.footer.items.length)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should create independent copy (not reference)', () => {
      fc.assert(
        fc.property(diyPageArb, diyTemplateArb, (page, template) => {
          const updatedPage = applyTemplate(page, template)
          
          // Config should be equivalent but not the same reference
          expect(configsAreEquivalent(updatedPage.config, template.config)).toBe(true)
          expect(updatedPage.config).not.toBe(template.config)
          expect(updatedPage.config.page).not.toBe(template.config.page)
          expect(updatedPage.config.components).not.toBe(template.config.components)
          expect(updatedPage.config.footer).not.toBe(template.config.footer)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should be idempotent - applying same template twice produces same result', () => {
      fc.assert(
        fc.property(diyPageArb, diyTemplateArb, (page, template) => {
          const updatedPage1 = applyTemplate(page, template)
          const updatedPage2 = applyTemplate(updatedPage1, template)
          
          // Both applications should produce equivalent configs
          expect(configsAreEquivalent(updatedPage1.config, updatedPage2.config)).toBe(true)
          
          return true
        }),
        { numRuns: 100 }
      )
    })
  })

  /**
   * **Feature: diy-enhancement, Property 9: Save As Template Preserves Configuration**
   * **Validates: Requirements 7.5**
   * 
   * *For any* page configuration, saving it as a template should create a template 
   * whose configuration is equivalent to the original page configuration.
   */
  describe('Property 9: Save As Template Preserves Configuration', () => {
    it('should preserve page config when saving as template', () => {
      fc.assert(
        fc.property(
          diyPageArb,
          fc.string({ minLength: 1, maxLength: 100 }),
          templateCategoryArb,
          fc.string({ maxLength: 200 }),
          (page, name, category, thumbnail) => {
            const template = savePageAsTemplate(page, name, category, thumbnail)
            
            // Template config should be equivalent to page config
            expect(configsAreEquivalent(template.config, page.config)).toBe(true)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should set correct template metadata', () => {
      fc.assert(
        fc.property(
          diyPageArb,
          fc.string({ minLength: 1, maxLength: 100 }),
          templateCategoryArb,
          fc.string({ maxLength: 200 }),
          (page, name, category, thumbnail) => {
            const template = savePageAsTemplate(page, name, category, thumbnail)
            
            // Template metadata should match input
            expect(template.name).toBe(name)
            expect(template.category).toBe(category)
            expect(template.thumbnail).toBe(thumbnail)
            expect(template.isSystem).toBe(false) // User-created templates are not system templates
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should generate unique template ID', () => {
      fc.assert(
        fc.property(
          diyPageArb,
          fc.string({ minLength: 1, maxLength: 100 }),
          templateCategoryArb,
          fc.string({ maxLength: 200 }),
          (page, name, category, thumbnail) => {
            const template1 = savePageAsTemplate(page, name, category, thumbnail)
            const template2 = savePageAsTemplate(page, name, category, thumbnail)
            
            // Each template should have a unique ID
            expect(template1.id).not.toBe(template2.id)
            expect(template1.id.length).toBeGreaterThan(0)
            expect(template2.id.length).toBeGreaterThan(0)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should create independent copy (not reference)', () => {
      fc.assert(
        fc.property(
          diyPageArb,
          fc.string({ minLength: 1, maxLength: 100 }),
          templateCategoryArb,
          fc.string({ maxLength: 200 }),
          (page, name, category, thumbnail) => {
            const template = savePageAsTemplate(page, name, category, thumbnail)
            
            // Config should be equivalent but not the same reference
            expect(configsAreEquivalent(template.config, page.config)).toBe(true)
            expect(template.config).not.toBe(page.config)
            expect(template.config.page).not.toBe(page.config.page)
            expect(template.config.components).not.toBe(page.config.components)
            expect(template.config.footer).not.toBe(page.config.footer)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve all components', () => {
      fc.assert(
        fc.property(
          diyPageArb,
          fc.string({ minLength: 1, maxLength: 100 }),
          templateCategoryArb,
          fc.string({ maxLength: 200 }),
          (page, name, category, thumbnail) => {
            const template = savePageAsTemplate(page, name, category, thumbnail)
            
            // Component count should match
            expect(template.config.components.length).toBe(page.config.components.length)
            
            // Each component should match
            for (let i = 0; i < page.config.components.length; i++) {
              expect(template.config.components[i].id).toBe(page.config.components[i].id)
              expect(template.config.components[i].type).toBe(page.config.components[i].type)
              expect(template.config.components[i].name).toBe(page.config.components[i].name)
              expect(template.config.components[i].isHidden).toBe(page.config.components[i].isHidden)
            }
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve page settings', () => {
      fc.assert(
        fc.property(
          diyPageArb,
          fc.string({ minLength: 1, maxLength: 100 }),
          templateCategoryArb,
          fc.string({ maxLength: 200 }),
          (page, name, category, thumbnail) => {
            const template = savePageAsTemplate(page, name, category, thumbnail)
            
            // Page settings should match
            expect(template.config.page.title).toBe(page.config.page.title)
            expect(template.config.page.backgroundColor).toBe(page.config.page.backgroundColor)
            expect(template.config.page.backgroundImage).toBe(page.config.page.backgroundImage)
            expect(template.config.page.backgroundMode).toBe(page.config.page.backgroundMode)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve footer config', () => {
      fc.assert(
        fc.property(
          diyPageArb,
          fc.string({ minLength: 1, maxLength: 100 }),
          templateCategoryArb,
          fc.string({ maxLength: 200 }),
          (page, name, category, thumbnail) => {
            const template = savePageAsTemplate(page, name, category, thumbnail)
            
            // Footer config should match
            expect(template.config.footer.enabled).toBe(page.config.footer.enabled)
            expect(template.config.footer.style).toBe(page.config.footer.style)
            expect(template.config.footer.backgroundColor).toBe(page.config.footer.backgroundColor)
            expect(template.config.footer.activeColor).toBe(page.config.footer.activeColor)
            expect(template.config.footer.inactiveColor).toBe(page.config.footer.inactiveColor)
            expect(template.config.footer.items.length).toBe(page.config.footer.items.length)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })
  })

  /**
   * Round-trip test: Save as template then apply should preserve config
   */
  describe('Round-trip: Save then Apply', () => {
    it('should preserve config through save-as-template then apply cycle', () => {
      fc.assert(
        fc.property(
          diyPageArb,
          diyPageArb,
          fc.string({ minLength: 1, maxLength: 100 }),
          templateCategoryArb,
          fc.string({ maxLength: 200 }),
          (sourcePage, targetPage, name, category, thumbnail) => {
            // Save source page as template
            const template = savePageAsTemplate(sourcePage, name, category, thumbnail)
            
            // Apply template to target page
            const updatedPage = applyTemplate(targetPage, template)
            
            // Updated page config should be equivalent to source page config
            expect(configsAreEquivalent(updatedPage.config, sourcePage.config)).toBe(true)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should be idempotent through multiple save-apply cycles', () => {
      fc.assert(
        fc.property(
          diyPageArb,
          diyPageArb,
          fc.string({ minLength: 1, maxLength: 100 }),
          templateCategoryArb,
          fc.string({ maxLength: 200 }),
          (sourcePage, targetPage, name, category, thumbnail) => {
            // First cycle
            const template1 = savePageAsTemplate(sourcePage, name, category, thumbnail)
            const page1 = applyTemplate(targetPage, template1)
            
            // Second cycle
            const template2 = savePageAsTemplate(page1, name, category, thumbnail)
            const page2 = applyTemplate(targetPage, template2)
            
            // Both should produce equivalent configs
            expect(configsAreEquivalent(page1.config, page2.config)).toBe(true)
            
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
    it('should handle empty component list', () => {
      const emptyConfig = createEmptyConfig()
      const page: DiyPage = {
        id: 'test-page',
        name: 'Test Page',
        type: 'custom',
        config: emptyConfig,
        isPublished: false,
        isHome: false
      }
      
      const template = savePageAsTemplate(page, 'Empty Template', 'retail', '')
      expect(template.config.components.length).toBe(0)
      
      const updatedPage = applyTemplate(page, template)
      expect(updatedPage.config.components.length).toBe(0)
    })

    it('should handle page with many components', () => {
      fc.assert(
        fc.property(
          fc.array(diyComponentArb, { minLength: 50, maxLength: 100 }),
          (components) => {
            const config: DiyPageConfig = {
              page: { title: 'Test', backgroundColor: '#fff', backgroundImage: '', backgroundMode: 'cover' },
              components,
              footer: createEmptyConfig().footer
            }
            
            const page: DiyPage = {
              id: 'test-page',
              name: 'Test Page',
              type: 'custom',
              config,
              isPublished: false,
              isHome: false
            }
            
            const template = savePageAsTemplate(page, 'Large Template', 'retail', '')
            expect(template.config.components.length).toBe(components.length)
            
            const emptyPage: DiyPage = {
              id: 'empty-page',
              name: 'Empty Page',
              type: 'custom',
              config: createEmptyConfig(),
              isPublished: false,
              isHome: false
            }
            
            const updatedPage = applyTemplate(emptyPage, template)
            expect(updatedPage.config.components.length).toBe(components.length)
            
            return true
          }
        ),
        { numRuns: 10 }
      )
    })
  })
})
