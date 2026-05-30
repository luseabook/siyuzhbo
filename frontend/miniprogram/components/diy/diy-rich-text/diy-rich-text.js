const { featureSwitchStore } = require('../../../store/featureSwitch')

const VIDEO_TAG_PATTERN = /<video\b[^>]*(?:\/>|>[\s\S]*?<\/video>)/gi

/**
 * DIY富文本组件
 * 支持HTML内容渲染，可配置背景和内边距
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    // 富文本配置
    config: {
      type: Object,
      value: {
        content: '',
        backgroundColor: '#ffffff',
        padding: 24,
        borderRadius: 16,
        showBackground: true
      }
    }
  },

  data: {
    // 处理后的节点
    nodes: []
  },

  observers: {
    'config.content': function(content) {
      this.processContent(content)
    }
  },

  lifetimes: {
    attached() {
      const config = this.properties.config
      this.processContent(config && config.content)
    }
  },

  methods: {
    /**
     * 处理富文本内容
     * 将HTML字符串转换为小程序rich-text支持的格式
     */
    processContent(content) {
      if (!content) {
        this.setData({ nodes: [] })
        return
      }
      
      // 如果已经是数组格式（nodes），直接使用
      if (Array.isArray(content)) {
        this.setData({ nodes: content })
        return
      }
      
      // 处理HTML字符串
      let processedContent = content
      
      // 处理图片标签，添加样式使其自适应宽度
      processedContent = processedContent.replace(
        /<img([^>]*)>/gi,
        '<img$1 style="max-width:100%;height:auto;display:block;">'
      )
      
      // 审核安全：审核模式或配置未加载时，不渲染任何视频相关文案
      const videoReplacement = featureSwitchStore.isEnabled('video')
        ? '<p style="color:#999;text-align:center;">[视频内容请在APP中查看]</p>'
        : ''

      processedContent = processedContent.replace(VIDEO_TAG_PATTERN, videoReplacement)
      
      this.setData({ nodes: processedContent })
    },

    /**
     * 图片预览
     */
    onImageTap(e) {
      const { src } = e.detail
      if (src) {
        wx.previewImage({
          current: src,
          urls: [src]
        })
      }
    }
  }
})
