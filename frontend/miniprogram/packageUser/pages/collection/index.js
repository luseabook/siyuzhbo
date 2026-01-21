// packageUser/pages/collection/index.js - 我的收藏页面
// Requirements: 19.4 - 收藏商品展示、取消收藏、跳转商品详情
const app = getApp()
const userService = require('../../../services/user')

Page({
  data: {
    // 收藏列表
    collections: [],
    
    // 加载状态
    loading: true,
    loadingMore: false,
    noMore: false,
    
    // 分页
    page: 1,
    perPage: 10,
    total: 0,
    
    // 编辑模式
    editMode: false,
    selectedIds: [],
    
    // 删除中的商品ID
    removingIds: []
  },

  onLoad() {
    this.loadCollections(true)
  },

  onShow() {
    // 页面显示时刷新数据（可能从商品详情页取消收藏后返回）
    if (this.data.collections.length > 0) {
      this.loadCollections(true)
    }
  },

  onPullDownRefresh() {
    this.loadCollections(true).finally(() => {
      wx.stopPullDownRefresh()
    })
  },

  onReachBottom() {
    this.loadMore()
  },

  /**
   * 加载收藏列表
   * @param {boolean} refresh 是否刷新
   */
  async loadCollections(refresh = false) {
    const { page, perPage, loadingMore } = this.data
    
    // 防止重复加载
    if (!refresh && loadingMore) return
    
    const currentPage = refresh ? 1 : page
    
    this.setData({
      loading: refresh,
      loadingMore: !refresh
    })
    
    try {
      const result = await userService.getCollectionList({
        page: currentPage,
        per_page: perPage
      })
      
      const collections = result.data || result.list || []
      const total = result.total || collections.length
      
      // 格式化收藏数据
      const formattedCollections = collections.map(item => this.formatCollection(item))
      
      this.setData({
        collections: refresh ? formattedCollections : [...this.data.collections, ...formattedCollections],
        total,
        page: currentPage + 1,
        noMore: formattedCollections.length < perPage,
        loading: false,
        loadingMore: false,
        // 刷新时退出编辑模式
        editMode: refresh ? false : this.data.editMode,
        selectedIds: refresh ? [] : this.data.selectedIds
      })
    } catch (e) {
      console.error('加载收藏列表失败:', e)
      this.setData({
        loading: false,
        loadingMore: false
      })
      if (refresh) {
        wx.showToast({ title: '加载失败', icon: 'none' })
      }
    }
  },

  /**
   * 格式化收藏数据
   */
  formatCollection(item) {
    // 兼容不同的数据结构
    const product = item.product || item
    return {
      id: item.id || product.id,
      product_id: item.product_id || product.id,
      product: {
        id: product.id,
        name: product.name,
        image: product.image || product.cover || product.thumb,
        price: product.price,
        original_price: product.original_price || product.market_price,
        stock: product.stock,
        sales: product.sales || product.sold_count || 0,
        status: product.status,
        is_on_sale: product.is_on_sale !== false && product.status !== 'off_sale'
      },
      created_at: item.created_at || item.collect_time
    }
  },

  /**
   * 加载更多
   */
  loadMore() {
    if (this.data.noMore || this.data.loadingMore) return
    this.loadCollections(false)
  },

  /**
   * 跳转商品详情
   */
  goToProductDetail(e) {
    const { item } = e.currentTarget.dataset
    const productId = item.product_id || (item.product && item.product.id)
    
    if (!productId) return
    
    // 检查商品是否下架
    if (!(item.product && item.product.is_on_sale)) {
      wx.showToast({ title: '商品已下架', icon: 'none' })
      return
    }
    
    wx.navigateTo({
      url: '/packageGoods/pages/detail/index?id=' + productId
    })
  },

  /**
   * 切换编辑模式
   */
  toggleEditMode() {
    this.setData({
      editMode: !this.data.editMode,
      selectedIds: []
    })
  },

  /**
   * 选择/取消选择商品
   */
  onSelectItem(e) {
    const { id } = e.currentTarget.dataset
    const { selectedIds } = this.data
    
    const index = selectedIds.indexOf(id)
    if (index > -1) {
      selectedIds.splice(index, 1)
    } else {
      selectedIds.push(id)
    }
    
    this.setData({ selectedIds: [...selectedIds] })
  },

  /**
   * 全选/取消全选
   */
  onSelectAll() {
    const { collections, selectedIds } = this.data
    
    if (selectedIds.length === collections.length) {
      // 取消全选
      this.setData({ selectedIds: [] })
    } else {
      // 全选
      const allIds = collections.map(item => item.product_id || (item.product && item.product.id))
      this.setData({ selectedIds: allIds })
    }
  },

  /**
   * 取消单个收藏
   */
  async onRemoveItem(e) {
    const { item } = e.currentTarget.dataset
    const productId = item.product_id || (item.product && item.product.id)
    
    if (!productId) return
    
    // 防止重复操作
    if (this.data.removingIds.includes(productId)) return
    
    wx.showModal({
      title: '提示',
      content: '确定取消收藏该商品吗？',
      confirmColor: '#ff4d4f',
      success: async (res) => {
        if (res.confirm) {
          await this.removeCollection(productId)
        }
      }
    })
  },

  /**
   * 批量取消收藏
   */
  async onBatchRemove() {
    const { selectedIds } = this.data
    
    if (selectedIds.length === 0) {
      wx.showToast({ title: '请选择要取消的商品', icon: 'none' })
      return
    }
    
    wx.showModal({
      title: '提示',
      content: `确定取消收藏选中的${selectedIds.length}个商品吗？`,
      confirmColor: '#ff4d4f',
      success: async (res) => {
        if (res.confirm) {
          await this.batchRemoveCollections(selectedIds)
        }
      }
    })
  },

  /**
   * 执行取消收藏
   */
  async removeCollection(productId) {
    const { removingIds } = this.data
    
    this.setData({
      removingIds: [...removingIds, productId]
    })
    
    try {
      await userService.removeCollection(productId)
      
      // 从列表中移除
      const collections = this.data.collections.filter(
        item => (item.product_id || (item.product && item.product.id)) !== productId
      )
      
      this.setData({
        collections,
        total: this.data.total - 1,
        selectedIds: this.data.selectedIds.filter(id => id !== productId)
      })
      
      wx.showToast({ title: '已取消收藏', icon: 'success' })
    } catch (e) {
      console.error('取消收藏失败:', e)
      wx.showToast({ title: '取消失败', icon: 'none' })
    } finally {
      this.setData({
        removingIds: removingIds.filter(id => id !== productId)
      })
    }
  },

  /**
   * 批量取消收藏
   */
  async batchRemoveCollections(productIds) {
    this.setData({
      removingIds: [...this.data.removingIds, ...productIds]
    })
    
    wx.showLoading({ title: '处理中...' })
    
    try {
      // 逐个取消收藏
      const results = await Promise.allSettled(
        productIds.map(id => userService.removeCollection(id))
      )
      
      // 统计成功数量
      const successCount = results.filter(r => r.status === 'fulfilled').length
      const failCount = results.length - successCount
      
      // 从列表中移除成功的
      const successIds = productIds.filter((id, index) => results[index].status === 'fulfilled')
      const collections = this.data.collections.filter(
        item => !successIds.includes(item.product_id || (item.product && item.product.id))
      )
      
      this.setData({
        collections,
        total: this.data.total - successCount,
        selectedIds: [],
        editMode: collections.length > 0 ? this.data.editMode : false
      })
      
      wx.hideLoading()
      
      if (failCount > 0) {
        wx.showToast({ title: `${successCount}个成功，${failCount}个失败`, icon: 'none' })
      } else {
        wx.showToast({ title: '已取消收藏', icon: 'success' })
      }
    } catch (e) {
      console.error('批量取消收藏失败:', e)
      wx.hideLoading()
      wx.showToast({ title: '操作失败', icon: 'none' })
    } finally {
      this.setData({
        removingIds: this.data.removingIds.filter(id => !productIds.includes(id))
      })
    }
  },

  /**
   * 去逛逛
   */
  goShopping() {
    wx.switchTab({ url: '/pages/index/index' })
  }
})
