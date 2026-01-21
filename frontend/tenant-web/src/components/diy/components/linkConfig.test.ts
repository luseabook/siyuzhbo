/**
 * DIY 链接配置一致性测试
 * Property 3: Link Configuration Consistency
 * Validates: Requirements 5.3
 * 
 * **Feature: diy-enhancement, Property 3: Link Configuration Consistency**
 */

import { describe, it, expect } from 'vitest'
import * as fc from 'fast-check'
import type {
  LinkConfig,
  LinkType,
  ComponentType,
  BannerProps,
  NoticeProps,
  TitleProps,
  ImageAdProps,
  MagicCubeProps,
  NavMenuProps
} from './types'
import { isValidLinkConfig } from './types'
import {
  defaultBannerProps,
  defaultNoticeProps,
  defaultTitleProps,
  defaultImageAdProps,
  defaultMagicCubeProps,
  defaultNavMenuProps,
  defaultLinkConfig,
  componentConfigs
} from './defaults'

/**
 * All valid link types
 */
const validLinkTypes: LinkType[] = ['none', 'product', 'category', 'page', 'live', 'url']

/**
 * Arbitrary for generating valid link types
 */
const linkTypeArb = fc.constantFrom(...validLinkTypes)

/**
 * Arbitrary for generating valid link values based on type
 */
const linkValueArb = (type: LinkType): fc.Arbitrary<string> => {
  switch (type) {
    case 'none':
      return fc.constant('')
    case 'product':
    case 'category':
    case 'live':
      return fc.integer({ min: 1, max: 999999 }).map(n => n.toString())
    case 'page':
      return fc.constantFrom(
        '/pages/index/index',
        '/pages/category/index',
        '/pages/cart/index',
        '/pages/user/index',
        '/pages/product/detail?id=1'
      )
    case 'url':
      return fc.webUrl()
    default:
      return fc.constant('')
  }
}

/**
 * Arbitrary for generating valid LinkConfig objects
 */
const linkConfigArb: fc.Arbitrary<LinkConfig> = linkTypeArb.chain(type =>
  fc.record({
    type: fc.constant(type),
    value: linkValueArb(type),
    title: fc.option(fc.string({ minLength: 0, maxLength: 50 }), { nil: undefined })
  })
)

/**
 * Arbitrary for generating invalid link configs (for negative testing)
 */
const invalidLinkConfigArb = fc.oneof(
  // Missing type
  fc.record({
    value: fc.string(),
    title: fc.string()
  }),
  // Invalid type
  fc.record({
    type: fc.string().filter(s => !validLinkTypes.includes(s as LinkType)),
    value: fc.string(),
    title: fc.string()
  }),
  // Missing value
  fc.record({
    type: linkTypeArb
  }),
  // Non-object values
  fc.constant(null),
  fc.constant(undefined),
  fc.string(),
  fc.integer()
)

/**
 * Components that contain link configurations
 */
const componentsWithLinks: ComponentType[] = [
  'banner',    // images[].link
  'notice',    // notices[].link
  'title',     // moreLink
  'imageAd',   // images[].link
  'magicCube', // items[].link
  'navMenu'    // items[].link
]

/**
 * Check if a link config follows the unified interface
 */
function followsLinkInterface(link: unknown): boolean {
  if (typeof link !== 'object' || link === null) {
    return false
  }
  const linkObj = link as Record<string, unknown>
  
  // Must have 'type' property that is a valid LinkType
  if (typeof linkObj.type !== 'string' || !validLinkTypes.includes(linkObj.type as LinkType)) {
    return false
  }
  
  // Must have 'value' property that is a string
  if (typeof linkObj.value !== 'string') {
    return false
  }
  
  // 'title' is optional but if present must be a string
  if ('title' in linkObj && linkObj.title !== undefined && typeof linkObj.title !== 'string') {
    return false
  }
  
  return true
}

describe('DIY Link Configuration', () => {
  /**
   * **Feature: diy-enhancement, Property 3: Link Configuration Consistency**
   * **Validates: Requirements 5.3**
   * 
   * *For any* component that contains link configuration, the link should follow 
   * the unified LinkConfig interface with type and value properties.
   */
  describe('Property 3: Link Configuration Consistency', () => {
    it('should validate any valid LinkConfig object', () => {
      fc.assert(
        fc.property(linkConfigArb, (linkConfig) => {
          // Valid link configs should pass validation
          expect(isValidLinkConfig(linkConfig)).toBe(true)
          
          // Should have required properties
          expect(linkConfig.type).toBeDefined()
          expect(validLinkTypes.includes(linkConfig.type)).toBe(true)
          expect(typeof linkConfig.value).toBe('string')
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should reject invalid LinkConfig objects', () => {
      fc.assert(
        fc.property(invalidLinkConfigArb, (invalidConfig) => {
          // Invalid configs should fail validation
          expect(isValidLinkConfig(invalidConfig)).toBe(false)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should have consistent link structure in Banner component', () => {
      fc.assert(
        fc.property(
          fc.array(linkConfigArb, { minLength: 0, maxLength: 5 }),
          (links) => {
            const bannerProps: BannerProps = {
              ...defaultBannerProps,
              images: links.map((link, index) => ({
                url: `https://example.com/image${index}.jpg`,
                link
              }))
            }
            
            // All links in banner images should follow the interface
            bannerProps.images.forEach(image => {
              expect(followsLinkInterface(image.link)).toBe(true)
              expect(isValidLinkConfig(image.link)).toBe(true)
            })
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should have consistent link structure in Notice component', () => {
      fc.assert(
        fc.property(
          fc.array(linkConfigArb, { minLength: 1, maxLength: 5 }),
          (links) => {
            const noticeProps: NoticeProps = {
              ...defaultNoticeProps,
              notices: links.map((link, index) => ({
                text: `Notice ${index}`,
                link
              }))
            }
            
            // All links in notices should follow the interface
            noticeProps.notices.forEach(notice => {
              expect(followsLinkInterface(notice.link)).toBe(true)
              expect(isValidLinkConfig(notice.link)).toBe(true)
            })
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should have consistent link structure in Title component', () => {
      fc.assert(
        fc.property(linkConfigArb, (link) => {
          const titleProps: TitleProps = {
            ...defaultTitleProps,
            moreLink: link
          }
          
          // moreLink should follow the interface
          expect(followsLinkInterface(titleProps.moreLink)).toBe(true)
          expect(isValidLinkConfig(titleProps.moreLink)).toBe(true)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should have consistent link structure in ImageAd component', () => {
      fc.assert(
        fc.property(
          fc.array(linkConfigArb, { minLength: 0, maxLength: 4 }),
          (links) => {
            const imageAdProps: ImageAdProps = {
              ...defaultImageAdProps,
              images: links.map((link, index) => ({
                url: `https://example.com/ad${index}.jpg`,
                link
              }))
            }
            
            // All links in image ads should follow the interface
            imageAdProps.images.forEach(image => {
              expect(followsLinkInterface(image.link)).toBe(true)
              expect(isValidLinkConfig(image.link)).toBe(true)
            })
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should have consistent link structure in MagicCube component', () => {
      fc.assert(
        fc.property(
          fc.array(linkConfigArb, { minLength: 0, maxLength: 9 }),
          (links) => {
            const magicCubeProps: MagicCubeProps = {
              ...defaultMagicCubeProps,
              items: links.map((link, index) => ({
                image: `https://example.com/cube${index}.jpg`,
                link
              }))
            }
            
            // All links in magic cube items should follow the interface
            magicCubeProps.items.forEach(item => {
              expect(followsLinkInterface(item.link)).toBe(true)
              expect(isValidLinkConfig(item.link)).toBe(true)
            })
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should have consistent link structure in NavMenu component', () => {
      fc.assert(
        fc.property(
          fc.array(linkConfigArb, { minLength: 0, maxLength: 8 }),
          (links) => {
            const navMenuProps: NavMenuProps = {
              ...defaultNavMenuProps,
              items: links.map((link, index) => ({
                icon: 'home',
                text: `Menu ${index}`,
                link
              }))
            }
            
            // All links in nav menu items should follow the interface
            navMenuProps.items.forEach(item => {
              expect(followsLinkInterface(item.link)).toBe(true)
              expect(isValidLinkConfig(item.link)).toBe(true)
            })
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should have default link config following the interface', () => {
      // Default link config should be valid
      expect(isValidLinkConfig(defaultLinkConfig)).toBe(true)
      expect(followsLinkInterface(defaultLinkConfig)).toBe(true)
      expect(defaultLinkConfig.type).toBe('none')
      expect(defaultLinkConfig.value).toBe('')
    })

    it('should preserve link config properties through assignment', () => {
      fc.assert(
        fc.property(linkConfigArb, (originalLink) => {
          // Simulate assigning link config to a component
          const assignedLink: LinkConfig = { ...originalLink }
          
          // Properties should be preserved
          expect(assignedLink.type).toBe(originalLink.type)
          expect(assignedLink.value).toBe(originalLink.value)
          expect(assignedLink.title).toBe(originalLink.title)
          
          // Should still be valid
          expect(isValidLinkConfig(assignedLink)).toBe(true)
          
          return true
        }),
        { numRuns: 100 }
      )
    })
  })

  describe('Link Type Validation', () => {
    it('should accept all valid link types', () => {
      validLinkTypes.forEach(type => {
        const link: LinkConfig = { type, value: '' }
        expect(isValidLinkConfig(link)).toBe(true)
      })
    })

    it('should reject invalid link types', () => {
      fc.assert(
        fc.property(
          fc.string().filter(s => !validLinkTypes.includes(s as LinkType)),
          (invalidType) => {
            const link = { type: invalidType, value: '' }
            expect(isValidLinkConfig(link)).toBe(false)
            return true
          }
        ),
        { numRuns: 100 }
      )
    })
  })

  describe('Link Value Validation', () => {
    it('should accept string values for all link types', () => {
      fc.assert(
        fc.property(
          linkTypeArb,
          fc.string(),
          (type, value) => {
            const link: LinkConfig = { type, value }
            expect(isValidLinkConfig(link)).toBe(true)
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should reject non-string values', () => {
      fc.assert(
        fc.property(
          linkTypeArb,
          fc.oneof(fc.integer(), fc.boolean(), fc.constant(null), fc.constant(undefined)),
          (type, invalidValue) => {
            const link = { type, value: invalidValue }
            expect(isValidLinkConfig(link)).toBe(false)
            return true
          }
        ),
        { numRuns: 100 }
      )
    })
  })

  describe('Components with Links Configuration', () => {
    it('should have link configs in default props for components that support links', () => {
      // Check that components with links have proper default link configs
      expect(isValidLinkConfig(defaultTitleProps.moreLink)).toBe(true)
      
      // Notice items should have valid links
      defaultNoticeProps.notices.forEach(notice => {
        expect(isValidLinkConfig(notice.link)).toBe(true)
      })
    })

    it('should identify components that contain link configurations', () => {
      // These components should support links
      const expectedComponentsWithLinks = ['banner', 'notice', 'title', 'imageAd', 'magicCube', 'navMenu']
      
      expectedComponentsWithLinks.forEach(type => {
        expect(componentsWithLinks.includes(type as ComponentType)).toBe(true)
      })
    })
  })
})
