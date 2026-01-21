// components/common/lazy-image/lazy-image.js
// 懒加载图片组件
// **Validates: Requirements 27.2**

const { imageOptimizer } = require('../../../utils/performance')

Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    // 图片地址
    src: {
      type: String,
      value: ''
    },
    // 图片模式
    mode: {
      type: String,
      value: 'aspectFill'
    },
    // 显示宽度(rpx)
    width: {
      type: Number,
      value: 0
    },
    // 显示高度(rpx)
    height: {
      type: Number,
      value: 0
    },
    // 是否启用懒加载
    lazyLoad: {
      type: Boolean,
      value: true
    },
    // 是否启用图片优化
    optimize: {
      type: Boolean,
      value: true
    },
    // 图片质量(1-100)
    quality: {
      type: Number,
      value: 80
    },
    // 占位图
    placeholder: {
      type: String,
      value: ''
    },
    // 错误图
    errorImage: {
      type: String,
      value: ''
    },
    // 是否显示加载动画
    showLoading: {
      type: Boolean,
      value: true
    },
    // 圆角
    borderRadius: {
      type: String,
      value: '0'
    },
    // 自定义类名
    customClass: {
      type: String,
      value: ''
    }
  },

  data: {
    optimizedSrc: '',
    loading: true,
    error: false,
    imageStyle: ''
  },

  observers: {
    'src, width, height, quality, optimize': function(src, width, height, quality, optimize) {
      this.updateImageSrc()
    },
    'width, height, borderRadius': function(width, height, borderRadius) {
      this.updateImageStyle()
    }
  },

  lifetimes: {
    attached() {
      this.updateImageSrc()
      this.updateImageStyle()
    }
  },

  methods: {
    /**
     * 更新图片地址
     */
    updateImageSrc() {
      const { src, width, height, quality, optimize } = this.properties
      
      if (!src) {
        this.setData({ optimizedSrc: '', loading: false })
        return
      }
      
      let optimizedSrc = src
      
      // 应用图片优化
      if (optimize) {
        // 将rpx转换为px (假设屏幕宽度750rpx = 375px)
        const pxWidth = width > 0 ? Math.ceil(width / 2) : 0
        const pxHeight = height > 0 ? Math.ceil(height / 2) : 0
        
        optimizedSrc = imageOptimizer.getOptimizedUrl(src, {
          width: pxWidth,
          height: pxHeight,
          quality
        })
      }
      
      this.setData({
        optimizedSrc,
        loading: true,
        error: false
      })
    },

    /**
     * 更新图片样式
     */
    updateImageStyle() {
      const { width, height, borderRadius } = this.properties
      const styles = []
      
      if (width > 0) {
        styles.push(`width: ${width}rpx`)
      }
      if (height > 0) {
        styles.push(`height: ${height}rpx`)
      }
      if (borderRadius && borderRadius !== '0') {
        styles.push(`border-radius: ${borderRadius}`)
      }
      
      this.setData({
        imageStyle: styles.join('; ')
      })
    },

    /**
     * 图片加载完成
     */
    onLoad(e) {
      this.setData({ loading: false, error: false })
      this.triggerEvent('load', e.detail)
    },

    /**
     * 图片加载失败
     */
    onError(e) {
      this.setData({ loading: false, error: true })
      this.triggerEvent('error', e.detail)
    },

    /**
     * 图片点击
     */
    onTap(e) {
      this.triggerEvent('tap', e.detail)
    },

    /**
     * 预览图片
     */
    preview() {
      const { src } = this.properties
      if (src) {
        wx.previewImage({
          urls: [src],
          current: src
        })
      }
    }
  }
})
