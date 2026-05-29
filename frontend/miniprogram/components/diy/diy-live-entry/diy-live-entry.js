/**
 * DIY直播入口组件
 * 调用live.js服务获取直播间列表
 */
const { getLiveRooms } = require('../../../services/live')
const { featureSwitchStore } = require('../../../store/featureSwitch')

Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    config: {
      type: Object,
      value: {
        title: '直播中',
        showTitle: true,
        limit: 2,
        style: 'card'
      }
    }
  },

  data: {
    rooms: [],
    loading: true,
    hidden: false
  },

  lifetimes: {
    attached() {
      return this.loadRooms()
    }
  },

  methods: {
    async loadRooms() {
      if (!featureSwitchStore.enableLive) {
        this.setData({ rooms: [], loading: false, hidden: true })
        return
      }

      try {
        this.setData({ loading: true, hidden: false })
        const limit = this.data.config.limit || 2
        const res = await getLiveRooms({ per_page: limit, status: 'live' })
        const rooms = res.data || res || []
        this.setData({ rooms: rooms.slice(0, limit), loading: false })
      } catch (e) {
        console.error('加载直播间失败:', e)
        this.setData({ rooms: [], loading: false })
      }
    },

    onRoomTap(e) {
      if (!featureSwitchStore.enableLive) return
      const { item, index } = e.currentTarget.dataset
      // 只触发事件，由父组件处理跳转逻辑
      this.triggerEvent('tap', { item, index })
    },

    onMoreTap() {
      if (!featureSwitchStore.enableLive) return
      // 只触发事件，由父组件处理跳转逻辑
      this.triggerEvent('moretap')
    }
  }
})
