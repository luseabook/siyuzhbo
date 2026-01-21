/**
 * DIY优惠券组件
 * 调用coupon.js服务获取可领取优惠券
 */
const { getAvailableCoupons, claimCoupon } = require('../../../services/coupon')

Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    config: {
      type: Object,
      value: {
        title: '优惠券',
        showTitle: true,
        limit: 3,
        style: 'card'
      }
    }
  },

  data: {
    coupons: [],
    loading: true
  },

  lifetimes: {
    attached() {
      this.loadCoupons()
    }
  },

  methods: {
    async loadCoupons() {
      try {
        this.setData({ loading: true })
        const limit = this.data.config.limit || 3
        const res = await getAvailableCoupons({ per_page: limit })
        const coupons = res.data || res || []
        this.setData({ coupons: coupons.slice(0, limit), loading: false })
      } catch (e) {
        console.error('加载优惠券失败:', e)
        this.setData({ coupons: [], loading: false })
      }
    },

    async onClaim(e) {
      const { id, index } = e.currentTarget.dataset
      if (!id) return

      try {
        wx.showLoading({ title: '领取中...' })
        await claimCoupon(id)
        wx.hideLoading()
        wx.showToast({ title: '领取成功', icon: 'success' })
        
        // 更新状态
        const coupons = [...this.data.coupons]
        coupons[index] = { ...coupons[index], claimed: true }
        this.setData({ coupons })
        
        this.triggerEvent('claim', { id, index })
      } catch (e) {
        wx.hideLoading()
        wx.showToast({ title: e.message || '领取失败', icon: 'none' })
      }
    },

    onTap(e) {
      const { item, index } = e.currentTarget.dataset
      this.triggerEvent('tap', { item, index })
    }
  }
})
