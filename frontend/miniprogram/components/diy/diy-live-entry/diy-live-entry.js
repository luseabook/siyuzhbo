/**
 * DIY直播入口组件
 * 调用live.js服务获取直播间列表
 */
const { getLiveRooms } = require('../../../services/live')
const { featureSwitchStore } = require('../../../store/featureSwitch')

const DEFAULT_AVATAR = '/assets/images/default-avatar.png'
const DEFAULT_COVER = '/assets/images/default-cover.png'
const VALID_LAYOUTS = {
  card: true,
  list: true,
  float: true
}

function resolveDisplayStyle(config = {}) {
  const rawStyle = config.layout || config.style || 'card'
  if (VALID_LAYOUTS[rawStyle]) {
    return rawStyle
  }

  return 'card'
}

function resolveSourceStatus(source) {
  const sourceStatusMap = {
    live: 'live',
    upcoming: 'pending',
    replay: 'ended'
  }

  return sourceStatusMap[source] || ''
}

function resolveLimit(config = {}, displayStyle) {
  const parsedLimit = Number(config.limit)
  if (Number.isFinite(parsedLimit) && parsedLimit > 0) {
    return parsedLimit
  }

  return displayStyle === 'float' ? 1 : 2
}

function normalizeRoom(room = {}) {
  const anchor = room.anchor || {}
  return {
    ...room,
    cover_image: room.cover_image || room.cover || room.image || DEFAULT_COVER,
    anchor_avatar: room.anchor_avatar || room.anchorAvatar || anchor.avatar || DEFAULT_AVATAR,
    anchor_name: room.anchor_name || room.anchorName || anchor.nickname || anchor.name || '主播'
  }
}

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
        style: 'card',
        layout: 'card',
        source: 'live',
        showStatus: true,
        showViewers: true
      }
    }
  },

  data: {
    rooms: [],
    loading: true,
    hidden: false,
    displayStyle: 'card'
  },

  lifetimes: {
    attached() {
      return this.loadRooms()
    }
  },

  methods: {
    async loadRooms() {
      const config = this.data.config || {}
      const displayStyle = resolveDisplayStyle(config)

      if (!featureSwitchStore.enableLive) {
        this.setData({ rooms: [], loading: false, hidden: true, displayStyle })
        return
      }

      try {
        this.setData({ loading: true, hidden: false, displayStyle })
        const limit = resolveLimit(config, displayStyle)
        const params = { per_page: limit }
        const status = resolveSourceStatus(config.source)

        if (status) {
          params.status = status
        }

        const res = await getLiveRooms(params)
        const rooms = res.data || res || []
        this.setData({
          rooms: rooms.slice(0, limit).map(normalizeRoom),
          loading: false,
          displayStyle
        })
      } catch (e) {
        console.error('加载直播间失败:', e)
        this.setData({ rooms: [], loading: false, displayStyle })
      }
    },

    onRoomTap(e) {
      if (!featureSwitchStore.enableLive) return
      const { item, index } = e.currentTarget.dataset
      // 只触发事件，由父组件处理跳转逻辑
      this.triggerEvent('roomtap', { item, index })
    },

    onMoreTap() {
      if (!featureSwitchStore.enableLive) return
      // 只触发事件，由父组件处理跳转逻辑
      this.triggerEvent('moretap')
    },

    onFloatTap() {
      if (!featureSwitchStore.enableLive) return
      const firstRoom = this.data.rooms && this.data.rooms[0]
      if (firstRoom) {
        this.triggerEvent('roomtap', { item: firstRoom, index: 0 })
        return
      }

      this.triggerEvent('moretap')
    }
  }
})
