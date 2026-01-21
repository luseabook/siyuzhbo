/**
 * DIY秒杀组件
 * 调用seckill.js服务获取秒杀活动
 */
const { getOngoingSeckillActivities } = require('../../../services/seckill')

Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    config: {
      type: Object,
      value: {
        title: '限时秒杀',
        showTitle: true,
        showCountdown: true,
        limit: 4,
        style: 'scroll'
      }
    }
  },

  data: {
    activities: [],
    loading: true,
    countdown: { hours: '00', minutes: '00', seconds: '00' }
  },

  lifetimes: {
    attached() {
      this.loadActivities()
      if (this.data.config.showCountdown) {
        this.startCountdown()
      }
    },
    detached() {
      this.stopCountdown()
    }
  },

  methods: {
    async loadActivities() {
      try {
        this.setData({ loading: true })
        const limit = this.data.config.limit || 4
        const activities = await getOngoingSeckillActivities(limit)
        this.setData({ activities, loading: false })
      } catch (e) {
        console.error('加载秒杀活动失败:', e)
        this.setData({ activities: [], loading: false })
      }
    },

    startCountdown() {
      // 假设活动结束时间为今天23:59:59
      const now = new Date()
      const endTime = new Date(now.getFullYear(), now.getMonth(), now.getDate(), 23, 59, 59)
      
      this.countdownTimer = setInterval(() => {
        const now = new Date().getTime()
        const distance = endTime.getTime() - now

        if (distance <= 0) {
          this.stopCountdown()
          this.setData({ countdown: { hours: '00', minutes: '00', seconds: '00' } })
          return
        }

        const hours = Math.floor(distance / (1000 * 60 * 60))
        const minutes = Math.floor((distance % (1000 * 60 * 60)) / (1000 * 60))
        const seconds = Math.floor((distance % (1000 * 60)) / 1000)

        this.setData({
          countdown: {
            hours: hours.toString().padStart(2, '0'),
            minutes: minutes.toString().padStart(2, '0'),
            seconds: seconds.toString().padStart(2, '0')
          }
        })
      }, 1000)
    },

    stopCountdown() {
      if (this.countdownTimer) {
        clearInterval(this.countdownTimer)
        this.countdownTimer = null
      }
    },

    onItemTap(e) {
      const { item, index } = e.currentTarget.dataset
      // 只触发事件，由父组件处理跳转逻辑
      this.triggerEvent('tap', { item, index })
    }
  }
})
