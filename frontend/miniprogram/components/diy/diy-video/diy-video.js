/**
 * DIY视频组件
 * 使用小程序video组件，支持自动播放、循环、静音等配置
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    config: {
      type: Object,
      value: {
        src: '',
        poster: '',
        autoplay: false,
        loop: false,
        muted: false,
        controls: true,
        height: 400
      }
    }
  },

  data: {
    playing: false
  },

  methods: {
    onPlay() {
      this.setData({ playing: true })
      this.triggerEvent('play')
    },

    onPause() {
      this.setData({ playing: false })
      this.triggerEvent('pause')
    },

    onEnded() {
      this.setData({ playing: false })
      this.triggerEvent('ended')
    },

    onError(e) {
      console.error('视频播放错误:', e.detail)
      this.triggerEvent('error', e.detail)
    }
  }
})
