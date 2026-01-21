/**
 * 序列化模块属性测试
 * Property-Based Testing for Serialization
 * 
 * **Feature: diy-enhancement, Properties 16-17: Serialization Properties**
 * **Validates: Requirements 10.1-10.4**
 */

import { describe, it, expect } from 'vitest'
import * as fc from 'fast-check'
import {
  serializeConfig,
  deserializeConfig,
  normalizeConfig,
  configsAreEquivalent,
  createEmptyConfig,
  cloneConfig
} from './serialization'
import type {
  DiyPageConfig,
  DIYComponent,
  PageSettings,
  FooterConfig,
  FooterItem,
  ComponentType,
  LinkConfig
} from './components/types'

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
 * Generate a valid link config
 */
const linkConfigArb: fc.Arbitrary<LinkConfig> = fc.record({
  type: fc.constantFrom('none', 'product', 'category', 'page', 'live', 'url'),
  value: fc.string({ minLength: 0, maxLength: 100 }),
  title: fc.option(fc.string({ minLength: 0, maxLength: 50 }), { nil: undefined })
})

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
 * Generate strings with special characters
 */
const specialCharStringArb: fc.Arbitrary<string> = fc.stringOf(
  fc.oneof(
    fc.char(),
    fc.constantFrom(
      '中', '文', '日', '本', '語', '한', '국', '어',
      '😀', '🎉', '🚀', '❤️', '✨',
      '<', '>', '&', '"', "'", '\\', '/',
      '\n', '\t', '\r',
      '€', '£', '¥', '©', '®', '™'
    )
  ),
  { minLength: 1, maxLength: 100 }
)

/**
 * Generate a component with special characters in name and props
 */
const componentWithSpecialCharsArb: fc.Arbitrary<DIYComponent> = fc.record({
  id: fc.uuid(),
  type: componentTypeArb,
  name: specialCharStringArb,
  props: fc.record({
    marginTop: fc.integer({ min: 0, max: 100 }),
    marginBottom: fc.integer({ min: 0, max: 100 }),
    marginLeft: fc.integer({ min: 0, max: 100 }),
    marginRight: fc.integer({ min: 0, max: 100 }),
    backgroundColor: fc.oneof(hexColorArb, fc.constant('')),
    backgroundImage: specialCharStringArb
  }),
  isHidden: fc.boolean()
})

/**
 * Generate page config with special characters
 */
const configWithSpecialCharsArb: fc.Arbitrary<DiyPageConfig> = fc.record({
  page: fc.record({
    title: specialCharStringArb,
    backgroundColor: fc.oneof(hexColorArb, fc.constant('#f5f5f5')),
    backgroundImage: specialCharStringArb,
    backgroundMode: fc.constantFrom('cover', 'contain', 'repeat')
  }),
  components: fc.array(componentWithSpecialCharsArb, { minLength: 1, maxLength: 10 }),
  footer: fc.record({
    enabled: fc.boolean(),
    style: fc.constantFrom('default', 'custom'),
    backgroundColor: fc.oneof(hexColorArb, fc.constant('#ffffff')),
    activeColor: fc.oneof(hexColorArb, fc.constant('#e93323')),
    inactiveColor: fc.oneof(hexColorArb, fc.constant('#999999')),
    items: fc.array(
      fc.record({
        icon: fc.string({ minLength: 1, maxLength: 30 }),
        activeIcon: fc.string({ minLength: 1, maxLength: 30 }),
        text: specialCharStringArb,
        link: fc.string({ minLength: 1, maxLength: 100 })
      }),
      { minLength: 1, maxLength: 5 }
    )
  })
})

// ============ Tests ============

describe('Serialization Property-Based Tests', () => {
  /**
   * **Feature: diy-enhancement, Property 16: Configuration Serialization Round Trip**
   * **Validates: Requirements 10.1, 10.2, 10.3**
   * 
   * *For any* valid page configuration, serializing to JSON and then deserializing 
   * should produce a configuration that is functionally equivalent to the original.
   */
  describe('Property 16: Configuration Serialization Round Trip', () => {
    it('should produce equivalent config after serialize then deserialize', () => {
      fc.assert(
        fc.property(diyPageConfigArb, (config) => {
          // Serialize
          const json = serializeConfig(config)
          
          // Deserialize
          const restored = deserializeConfig(json)
          
          // Should not be null
          expect(restored).not.toBeNull()
          
          // Should be equivalent
          expect(configsAreEquivalent(config, restored!)).toBe(true)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should preserve page settings after round trip', () => {
      fc.assert(
        fc.property(pageSettingsArb, (pageSettings) => {
          const config: DiyPageConfig = {
            page: pageSettings,
            components: [],
            footer: createEmptyConfig().footer
          }
          
          const json = serializeConfig(config)
          const restored = deserializeConfig(json)
          
          expect(restored).not.toBeNull()
          expect(restored!.page.title).toBe(pageSettings.title)
          expect(restored!.page.backgroundColor).toBe(pageSettings.backgroundColor)
          expect(restored!.page.backgroundImage).toBe(pageSettings.backgroundImage)
          expect(restored!.page.backgroundMode).toBe(pageSettings.backgroundMode)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should preserve component list after round trip', () => {
      fc.assert(
        fc.property(
          fc.array(diyComponentArb, { minLength: 1, maxLength: 10 }),
          (components) => {
            const config: DiyPageConfig = {
              page: createEmptyConfig().page,
              components,
              footer: createEmptyConfig().footer
            }
            
            const json = serializeConfig(config)
            const restored = deserializeConfig(json)
            
            expect(restored).not.toBeNull()
            expect(restored!.components.length).toBe(components.length)
            
            for (let i = 0; i < components.length; i++) {
              expect(restored!.components[i].id).toBe(components[i].id)
              expect(restored!.components[i].type).toBe(components[i].type)
              expect(restored!.components[i].name).toBe(components[i].name)
              expect(restored!.components[i].isHidden).toBe(components[i].isHidden)
            }
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve footer config after round trip', () => {
      fc.assert(
        fc.property(footerConfigArb, (footerConfig) => {
          const config: DiyPageConfig = {
            page: createEmptyConfig().page,
            components: [],
            footer: footerConfig
          }
          
          const json = serializeConfig(config)
          const restored = deserializeConfig(json)
          
          expect(restored).not.toBeNull()
          expect(restored!.footer.enabled).toBe(footerConfig.enabled)
          expect(restored!.footer.style).toBe(footerConfig.style)
          expect(restored!.footer.backgroundColor).toBe(footerConfig.backgroundColor)
          expect(restored!.footer.activeColor).toBe(footerConfig.activeColor)
          expect(restored!.footer.inactiveColor).toBe(footerConfig.inactiveColor)
          expect(restored!.footer.items.length).toBe(footerConfig.items.length)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should be idempotent - multiple round trips produce same result', () => {
      fc.assert(
        fc.property(diyPageConfigArb, (config) => {
          // First round trip
          const json1 = serializeConfig(config)
          const restored1 = deserializeConfig(json1)!
          
          // Second round trip
          const json2 = serializeConfig(restored1)
          const restored2 = deserializeConfig(json2)!
          
          // Third round trip
          const json3 = serializeConfig(restored2)
          const restored3 = deserializeConfig(json3)!
          
          // All should be equivalent
          expect(configsAreEquivalent(restored1, restored2)).toBe(true)
          expect(configsAreEquivalent(restored2, restored3)).toBe(true)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should produce valid JSON string', () => {
      fc.assert(
        fc.property(diyPageConfigArb, (config) => {
          const json = serializeConfig(config)
          
          // Should be a valid JSON string
          expect(() => JSON.parse(json)).not.toThrow()
          
          return true
        }),
        { numRuns: 100 }
      )
    })
  })

  /**
   * **Feature: diy-enhancement, Property 17: Special Characters Preserved in Serialization**
   * **Validates: Requirements 10.4**
   * 
   * *For any* component configuration containing special characters or Chinese text, 
   * serializing and deserializing should preserve all characters exactly.
   */
  describe('Property 17: Special Characters Preserved in Serialization', () => {
    it('should preserve Chinese characters in page title', () => {
      fc.assert(
        fc.property(
          fc.stringOf(fc.constantFrom('中', '文', '测', '试', '标', '题', '页', '面'), { minLength: 1, maxLength: 20 }),
          (chineseTitle) => {
            const config: DiyPageConfig = {
              page: {
                title: chineseTitle,
                backgroundColor: '#ffffff',
                backgroundImage: '',
                backgroundMode: 'cover'
              },
              components: [],
              footer: createEmptyConfig().footer
            }
            
            const json = serializeConfig(config)
            const restored = deserializeConfig(json)
            
            expect(restored).not.toBeNull()
            expect(restored!.page.title).toBe(chineseTitle)
            
            return true
          }
        ),
        { numRuns: 100 }
      )
    })

    it('should preserve special characters in component names', () => {
      fc.assert(
        fc.property(specialCharStringArb, (specialName) => {
          const config: DiyPageConfig = {
            page: createEmptyConfig().page,
            components: [{
              id: 'test-id',
              type: 'title',
              name: specialName,
              props: { marginTop: 0, marginBottom: 0, marginLeft: 0, marginRight: 0 },
              isHidden: false
            }],
            footer: createEmptyConfig().footer
          }
          
          const json = serializeConfig(config)
          const restored = deserializeConfig(json)
          
          expect(restored).not.toBeNull()
          expect(restored!.components[0].name).toBe(specialName)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should preserve emoji characters', () => {
      const emojiStrings = ['😀🎉🚀', '❤️✨🌟', '👍👎👏', '🔥💯🎯']
      
      emojiStrings.forEach(emoji => {
        const config: DiyPageConfig = {
          page: {
            title: emoji,
            backgroundColor: '#ffffff',
            backgroundImage: '',
            backgroundMode: 'cover'
          },
          components: [{
            id: 'emoji-test',
            type: 'title',
            name: emoji,
            props: { marginTop: 0, marginBottom: 0, marginLeft: 0, marginRight: 0 },
            isHidden: false
          }],
          footer: createEmptyConfig().footer
        }
        
        const json = serializeConfig(config)
        const restored = deserializeConfig(json)
        
        expect(restored).not.toBeNull()
        expect(restored!.page.title).toBe(emoji)
        expect(restored!.components[0].name).toBe(emoji)
      })
    })

    it('should preserve HTML special characters', () => {
      const htmlChars = ['<script>', '&amp;', '"quoted"', "'single'", 'a < b > c']
      
      htmlChars.forEach(htmlChar => {
        const config: DiyPageConfig = {
          page: {
            title: htmlChar,
            backgroundColor: '#ffffff',
            backgroundImage: '',
            backgroundMode: 'cover'
          },
          components: [],
          footer: createEmptyConfig().footer
        }
        
        const json = serializeConfig(config)
        const restored = deserializeConfig(json)
        
        expect(restored).not.toBeNull()
        expect(restored!.page.title).toBe(htmlChar)
      })
    })

    it('should preserve newlines and tabs', () => {
      const whitespaceStrings = ['line1\nline2', 'tab\there', 'mixed\n\t\r']
      
      whitespaceStrings.forEach(ws => {
        const config: DiyPageConfig = {
          page: {
            title: ws,
            backgroundColor: '#ffffff',
            backgroundImage: '',
            backgroundMode: 'cover'
          },
          components: [],
          footer: createEmptyConfig().footer
        }
        
        const json = serializeConfig(config)
        const restored = deserializeConfig(json)
        
        expect(restored).not.toBeNull()
        expect(restored!.page.title).toBe(ws)
      })
    })

    it('should preserve Unicode characters from various languages', () => {
      const unicodeStrings = [
        '日本語テスト',
        '한국어 테스트',
        'العربية',
        'עברית',
        'Ελληνικά',
        'Русский',
        'ไทย'
      ]
      
      unicodeStrings.forEach(unicode => {
        const config: DiyPageConfig = {
          page: {
            title: unicode,
            backgroundColor: '#ffffff',
            backgroundImage: '',
            backgroundMode: 'cover'
          },
          components: [],
          footer: createEmptyConfig().footer
        }
        
        const json = serializeConfig(config)
        const restored = deserializeConfig(json)
        
        expect(restored).not.toBeNull()
        expect(restored!.page.title).toBe(unicode)
      })
    })

    it('should preserve special characters in footer item text', () => {
      fc.assert(
        fc.property(specialCharStringArb, (specialText) => {
          const config: DiyPageConfig = {
            page: createEmptyConfig().page,
            components: [],
            footer: {
              enabled: true,
              style: 'default',
              backgroundColor: '#ffffff',
              activeColor: '#e93323',
              inactiveColor: '#999999',
              items: [{
                icon: 'home',
                activeIcon: 'home-fill',
                text: specialText,
                link: '/pages/index/index'
              }]
            }
          }
          
          const json = serializeConfig(config)
          const restored = deserializeConfig(json)
          
          expect(restored).not.toBeNull()
          expect(restored!.footer.items[0].text).toBe(specialText)
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should preserve complex config with mixed special characters', () => {
      fc.assert(
        fc.property(configWithSpecialCharsArb, (config) => {
          const json = serializeConfig(config)
          const restored = deserializeConfig(json)
          
          expect(restored).not.toBeNull()
          expect(configsAreEquivalent(config, restored!)).toBe(true)
          
          return true
        }),
        { numRuns: 100 }
      )
    })
  })

  /**
   * Additional tests for edge cases and error handling
   */
  describe('Edge Cases and Error Handling', () => {
    it('should handle empty config', () => {
      const emptyConfig = createEmptyConfig()
      const json = serializeConfig(emptyConfig)
      const restored = deserializeConfig(json)
      
      expect(restored).not.toBeNull()
      expect(restored!.components).toEqual([])
    })

    it('should return null for invalid JSON', () => {
      const invalidJson = 'not valid json {'
      const result = deserializeConfig(invalidJson)
      expect(result).toBeNull()
    })

    it('should normalize missing fields with defaults', () => {
      const partialJson = JSON.stringify({
        page: { title: 'Test' },
        components: []
      })
      
      const result = deserializeConfig(partialJson)
      
      expect(result).not.toBeNull()
      expect(result!.page.backgroundColor).toBeDefined()
      expect(result!.footer).toBeDefined()
      expect(result!.footer.items.length).toBeGreaterThan(0)
    })

    it('should filter out invalid components', () => {
      const jsonWithInvalidComponents = JSON.stringify({
        page: { title: 'Test', backgroundColor: '#fff', backgroundImage: '', backgroundMode: 'cover' },
        components: [
          { id: 'valid', type: 'title', name: 'Valid', props: {} },
          { invalid: 'component' },
          null,
          { id: 'also-valid', type: 'banner', name: 'Also Valid', props: {} }
        ],
        footer: { enabled: true, style: 'default', backgroundColor: '#fff', activeColor: '#e93323', inactiveColor: '#999', items: [] }
      })
      
      const result = deserializeConfig(jsonWithInvalidComponents)
      
      expect(result).not.toBeNull()
      expect(result!.components.length).toBe(2)
      expect(result!.components[0].id).toBe('valid')
      expect(result!.components[1].id).toBe('also-valid')
    })

    it('should handle deeply nested props', () => {
      fc.assert(
        fc.property(
          fc.record({
            nested: fc.record({
              deep: fc.record({
                value: fc.string()
              })
            })
          }),
          (nestedProps) => {
            const config: DiyPageConfig = {
              page: createEmptyConfig().page,
              components: [{
                id: 'nested-test',
                type: 'title',
                name: 'Nested',
                props: nestedProps as any,
                isHidden: false
              }],
              footer: createEmptyConfig().footer
            }
            
            const json = serializeConfig(config)
            const restored = deserializeConfig(json)
            
            expect(restored).not.toBeNull()
            expect(JSON.stringify(restored!.components[0].props)).toBe(JSON.stringify(nestedProps))
            
            return true
          }
        ),
        { numRuns: 50 }
      )
    })

    it('cloneConfig should create independent copy', () => {
      fc.assert(
        fc.property(diyPageConfigArb, (config) => {
          const cloned = cloneConfig(config)
          
          // Should be equivalent
          expect(configsAreEquivalent(config, cloned)).toBe(true)
          
          // But not the same reference
          expect(cloned).not.toBe(config)
          expect(cloned.page).not.toBe(config.page)
          expect(cloned.components).not.toBe(config.components)
          expect(cloned.footer).not.toBe(config.footer)
          
          // Modifying clone should not affect original
          cloned.page.title = 'Modified'
          expect(config.page.title).not.toBe('Modified')
          
          return true
        }),
        { numRuns: 50 }
      )
    })
  })
})
