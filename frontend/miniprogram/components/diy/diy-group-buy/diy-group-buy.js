/**
 * DIY拼团组件
 * 调用groupon.js服务获取拼团活动
 */
const { getOngoingGrouponActivities } = require('../../../services/groupon')

Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    config: {
      type: Object,
      value: {
        title: '拼团专区',
        showTitle: true,
        limit: 4,
        style: 'list'
      }
    }
  },

  data: {
    activities: [],
    loading: true
  },

  lifetimes: {
    attached() {
      this.loadActivities()
    }
  },

  methods: {
    async loadActivities() {
      try {
        this.setData({ loading: true })
        const limit = this.data.config.limit || 4
        const activities = await getOngoingGrouponActivities(limit)
        this.setData({ activities, loading: false })
      } catch (e) {
        console.error('加载拼团活动失败:', e)
        this.setData({ activities: [], loading: false })
      }
    },

    onItemTap(e) {
      const { item, index } = e.currentTarget.dataset
      // 只触发事件，由父组件处理跳转逻辑
      this.triggerEvent('tap', { item, index })
    }
  }
})
