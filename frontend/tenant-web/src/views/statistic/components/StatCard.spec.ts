/**
 * StatCard Component Property Tests
 * Property 1: 环比增长率显示正确性
 * Validates: Requirements 1.3, 2.5
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import * as fc from 'fast-check'
import StatCard from './StatCard.vue'

// Mock Element Plus icons
const mockIcon = { template: '<span></span>' }

describe('StatCard Component - Property Tests', () => {
  /**
   * Property 1: 环比增长率显示正确性
   * For any 统计指标的环比增长率值，当值大于等于0时显示红色上箭头，当值小于0时显示绿色下箭头
   */
  describe('Property 1: 环比增长率显示正确性', () => {
    it('should display red up arrow for non-negative percent values', () => {
      fc.assert(
        fc.property(
          fc.float({ min: 0, max: 1000, noNaN: true }),
          (percent) => {
            const wrapper = mount(StatCard, {
              props: {
                name: 'Test Stat',
                value: 100,
                percent: percent,
              },
              global: {
                stubs: {
                  ElTooltip: true,
                  ElIcon: true,
                  InfoFilled: mockIcon,
                  CaretTop: mockIcon,
                  CaretBottom: mockIcon,
                },
              },
            })

            const percentElement = wrapper.find('.stat-percent')
            expect(percentElement.exists()).toBe(true)

            // Check that the percent class is 'up' for non-negative values
            const upElements = wrapper.findAll('.up')
            expect(upElements.length).toBeGreaterThan(0)
          }
        ),
        { numRuns: 50 }
      )
    })

    it('should display green down arrow for negative percent values', () => {
      fc.assert(
        fc.property(
          fc.float({ min: -1000, max: Math.fround(-0.01), noNaN: true }),
          (percent) => {
            const wrapper = mount(StatCard, {
              props: {
                name: 'Test Stat',
                value: 100,
                percent: percent,
              },
              global: {
                stubs: {
                  ElTooltip: true,
                  ElIcon: true,
                  InfoFilled: mockIcon,
                  CaretTop: mockIcon,
                  CaretBottom: mockIcon,
                },
              },
            })

            const percentElement = wrapper.find('.stat-percent')
            expect(percentElement.exists()).toBe(true)

            // Check that the percent class is 'down' for negative values
            const downElements = wrapper.findAll('.down')
            expect(downElements.length).toBeGreaterThan(0)
          }
        ),
        { numRuns: 50 }
      )
    })

    it('should format percent value correctly (absolute value with 2 decimal places)', () => {
      fc.assert(
        fc.property(
          fc.float({ min: -100, max: 100, noNaN: true }),
          (percent) => {
            const wrapper = mount(StatCard, {
              props: {
                name: 'Test Stat',
                value: 100,
                percent: percent,
              },
              global: {
                stubs: {
                  ElTooltip: true,
                  ElIcon: true,
                  InfoFilled: mockIcon,
                  CaretTop: mockIcon,
                  CaretBottom: mockIcon,
                },
              },
            })

            const text = wrapper.find('.stat-percent').text()
            const expectedPercent = Math.abs(percent).toFixed(2)
            expect(text).toContain(expectedPercent)
          }
        ),
        { numRuns: 50 }
      )
    })

    it('should apply correct color classes based on percent sign', () => {
      // Test boundary case: exactly 0
      const wrapperZero = mount(StatCard, {
        props: {
          name: 'Test Stat',
          value: 100,
          percent: 0,
        },
        global: {
          stubs: {
            ElTooltip: true,
            ElIcon: true,
            InfoFilled: mockIcon,
            CaretTop: mockIcon,
            CaretBottom: mockIcon,
          },
        },
      })
      expect(wrapperZero.findAll('.up').length).toBeGreaterThan(0)
      expect(wrapperZero.findAll('.down').length).toBe(0)

      // Test positive value
      const wrapperPositive = mount(StatCard, {
        props: {
          name: 'Test Stat',
          value: 100,
          percent: 15.5,
        },
        global: {
          stubs: {
            ElTooltip: true,
            ElIcon: true,
            InfoFilled: mockIcon,
            CaretTop: mockIcon,
            CaretBottom: mockIcon,
          },
        },
      })
      expect(wrapperPositive.findAll('.up').length).toBeGreaterThan(0)

      // Test negative value
      const wrapperNegative = mount(StatCard, {
        props: {
          name: 'Test Stat',
          value: 100,
          percent: -8.3,
        },
        global: {
          stubs: {
            ElTooltip: true,
            ElIcon: true,
            InfoFilled: mockIcon,
            CaretTop: mockIcon,
            CaretBottom: mockIcon,
          },
        },
      })
      expect(wrapperNegative.findAll('.down').length).toBeGreaterThan(0)
    })
  })

  describe('Value Formatting', () => {
    it('should format large values with 万 suffix', () => {
      const wrapper = mount(StatCard, {
        props: {
          name: 'Test Stat',
          value: 125680,
          percent: 10,
        },
        global: {
          stubs: {
            ElTooltip: true,
            ElIcon: true,
            InfoFilled: mockIcon,
            CaretTop: mockIcon,
            CaretBottom: mockIcon,
          },
        },
      })

      const valueText = wrapper.find('.stat-value').text()
      expect(valueText).toContain('万')
    })

    it('should display string values as-is', () => {
      const wrapper = mount(StatCard, {
        props: {
          name: 'Test Stat',
          value: '11.67%',
          percent: 2.3,
        },
        global: {
          stubs: {
            ElTooltip: true,
            ElIcon: true,
            InfoFilled: mockIcon,
            CaretTop: mockIcon,
            CaretBottom: mockIcon,
          },
        },
      })

      const valueText = wrapper.find('.stat-value').text()
      expect(valueText).toBe('11.67%')
    })
  })

  describe('Icon Color Cycling', () => {
    it('should cycle through 4 colors based on colorIndex', () => {
      const expectedColors = ['#1890ff', '#00c050', '#ffab2b', '#b37feb']

      for (let i = 0; i < 8; i++) {
        const wrapper = mount(StatCard, {
          props: {
            name: 'Test Stat',
            value: 100,
            percent: 10,
            colorIndex: i,
          },
          global: {
            stubs: {
              ElTooltip: true,
              ElIcon: true,
              InfoFilled: mockIcon,
              CaretTop: mockIcon,
              CaretBottom: mockIcon,
            },
          },
        })

        const iconCircle = wrapper.find('.icon-circle')
        const style = iconCircle.attributes('style')
        expect(style).toContain(expectedColors[i % 4])
      }
    })
  })
})
