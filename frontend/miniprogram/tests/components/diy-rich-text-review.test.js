import { afterEach, beforeEach, describe, expect, it } from 'vitest'

const { featureSwitchStore } = require('../../store/featureSwitch')

describe('diy rich text review-mode video hiding', () => {
  let componentOptions
  let originalComponent

  beforeEach(() => {
    componentOptions = null
    originalComponent = global.Component
    global.Component = (options) => {
      componentOptions = options
    }

    featureSwitchStore.config = null
    featureSwitchStore.loading = false
    featureSwitchStore.loaded = false

    delete require.cache[require.resolve('../../components/diy/diy-rich-text/diy-rich-text.js')]
    require('../../components/diy/diy-rich-text/diy-rich-text.js')
  })

  afterEach(() => {
    global.Component = originalComponent
    featureSwitchStore.config = null
    featureSwitchStore.loading = false
    featureSwitchStore.loaded = false
  })

  it('removes video tags without rendering video copy in review mode', () => {
    featureSwitchStore.setConfig({
      review_mode: true,
      enable_live: true
    })

    const ctx = {
      data: {},
      setData(payload) {
        this.data = { ...this.data, ...payload }
      }
    }

    componentOptions.methods.processContent.call(
      ctx,
      '<p>商品介绍</p><video src="https://cdn.example.com/demo.mp4"></video><p>更多内容</p>'
    )

    expect(ctx.data.nodes).toContain('商品介绍')
    expect(ctx.data.nodes).toContain('更多内容')
    expect(ctx.data.nodes).not.toContain('<video')
    expect(ctx.data.nodes).not.toContain('视频')
  })

  it('removes self-closing video tags in review mode', () => {
    featureSwitchStore.setConfig({
      review_mode: true,
      enable_live: true
    })

    const ctx = {
      data: {},
      setData(payload) {
        this.data = { ...this.data, ...payload }
      }
    }

    componentOptions.methods.processContent.call(
      ctx,
      '<p>商品介绍</p><video src="https://cdn.example.com/demo.mp4" /><p>更多内容</p>'
    )

    expect(ctx.data.nodes).toContain('商品介绍')
    expect(ctx.data.nodes).toContain('更多内容')
    expect(ctx.data.nodes).not.toContain('<video')
    expect(ctx.data.nodes).not.toContain('demo.mp4')
  })
})
