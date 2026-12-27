// pages/cart/index.js - 购物车页面
const app = getApp()
const cartService = require('../../services/cart')
const { cartStore } = require('../../store/cart')
const { featureSwitchStore } = require('../../store/featureSwitch')

Page({
  data: {
    loading: true,
    cartItems: [],           // 有效商品
    invalidItems: [],        // 失效商品
    selectedAll: false,
    totalPrice: '0.00',
    selectedCount: 0,
    isLoggedIn: false,
    isEditing: false,        // 编辑模式
    showInvalidSection: true, // 是否显示失效商品区域
    enableCommerce: false     // 审核模式下隐藏结算能力
  },

  onLoad() {
    this.updateCommerceState()
    this.checkLoginState()
  },

  onShow() {
    // 设置TabBar选中状态
    if (typeof this.getTabBar === 'function' && this.getTabBar()) {
      this.getTabBar().setData({ selected: 2 })
    }
    const enableCommerce = this.updateCommerceState()
    this.checkLoginState()
    if (!enableCommerce) {
      this.setData({
        loading: false,
        cartItems: [],
        invalidItems: [],
        selectedCount: 0,
        totalPrice: '0.00',
        isEditing: false
      })
      wx.removeTabBarBadge({ index: 2 })
      return
    }
    if (app.globalData.isLoggedIn) {
      this.loadCart()
    }
  },

  updateCommerceState() {
    const enableCommerce = featureSwitchStore.enableCommerce
    if (this.data.enableCommerce !== enableCommerce) {
      this.setData({ enableCommerce })
    }
    return enableCommerce
  },

  // 下拉刷新
  onPullDownRefresh() {
    if (app.globalData.isLoggedIn) {
      this.loadCart().finally(() => {
        wx.stopPullDownRefresh()
      })
    } else {
      wx.stopPullDownRefresh()
    }
  },

  // 检查登录状态
  checkLoginState() {
    this.setData({ isLoggedIn: app.globalData.isLoggedIn })
  },

  // 加载购物车数据
  async loadCart() {
    this.setData({ loading: true })
    try {
      const items = await cartService.getCartList()
      
      // 分离有效和失效商品
      const cartItems = []
      const invalidItems = []
      
      items.forEach(item => {
        const formattedItem = {
          ...item,
          selected: item.selected !== false && item.available !== false
        }
        if (item.available === false) {
          invalidItems.push(formattedItem)
        } else {
          cartItems.push(formattedItem)
        }
      })
      
      this.setData({ 
        cartItems, 
        invalidItems,
        loading: false 
      })
      this.calculateTotal()
      
      // 同步到store
      cartStore.setItems([...cartItems, ...invalidItems])
    } catch (e) {
      console.error('加载购物车失败:', e)
      this.setData({ loading: false })
      wx.showToast({ title: '加载失败', icon: 'none' })
    }
  },

  // 选择/取消选择商品
  toggleSelect(e) {
    const { index } = e.currentTarget.dataset
    const item = this.data.cartItems[index]
    if (!item || item.available === false) return
    
    const cartItems = [...this.data.cartItems]
    cartItems[index].selected = !cartItems[index].selected
    this.setData({ cartItems })
    this.calculateTotal()
  },

  // 全选/取消全选
  toggleSelectAll() {
    const { cartItems, selectedAll } = this.data
    const newSelectedState = !selectedAll
    
    const updatedItems = cartItems.map(item => ({
      ...item,
      selected: item.available !== false ? newSelectedState : false
    }))
    
    this.setData({ 
      cartItems: updatedItems,
      selectedAll: newSelectedState
    })
    this.calculateTotal()
  },

  // 修改数量 - 使用stepper组件
  async onQuantityChange(e) {
    const { index } = e.currentTarget.dataset
    const newQuantity = e.detail
    const item = this.data.cartItems[index]
    
    if (!item || newQuantity === item.quantity) return
    
    // 检查库存
    if (newQuantity > item.stock) {
      wx.showToast({ title: '库存不足', icon: 'none' })
      return
    }
    
    // 乐观更新UI
    const cartItems = [...this.data.cartItems]
    const oldQuantity = cartItems[index].quantity
    cartItems[index].quantity = newQuantity
    this.setData({ cartItems })
    this.calculateTotal()
    
    try {
      await cartService.updateCartQuantity(item.id, newQuantity)
    } catch (e) {
      // 回滚
      cartItems[index].quantity = oldQuantity
      this.setData({ cartItems })
      this.calculateTotal()
      wx.showToast({ title: '修改失败', icon: 'none' })
    }
  },

  // 滑动删除 - 删除单个商品
  async onSwipeDelete(e) {
    const { index, type } = e.currentTarget.dataset
    const items = type === 'invalid' ? this.data.invalidItems : this.data.cartItems
    const item = items[index]
    
    if (!item) return
    
    try {
      await cartService.deleteCartItem(item.id)
      
      if (type === 'invalid') {
        const invalidItems = this.data.invalidItems.filter((_, i) => i !== index)
        this.setData({ invalidItems })
      } else {
        const cartItems = this.data.cartItems.filter((_, i) => i !== index)
        this.setData({ cartItems })
        this.calculateTotal()
      }
      
      wx.showToast({ title: '删除成功', icon: 'success' })
    } catch (e) {
      wx.showToast({ title: '删除失败', icon: 'none' })
    }
  },

  // 点击删除按钮（非滑动）
  async deleteItem(e) {
    const { index, type } = e.currentTarget.dataset
    const items = type === 'invalid' ? this.data.invalidItems : this.data.cartItems
    const item = items[index]
    
    if (!item) return
    
    wx.showModal({
      title: '提示',
      content: '确定删除该商品吗？',
      success: async (res) => {
        if (res.confirm) {
          await this.onSwipeDelete(e)
        }
      }
    })
  },

  // 清空失效商品
  async clearInvalidItems() {
    const { invalidItems } = this.data
    if (invalidItems.length === 0) return
    
    wx.showModal({
      title: '提示',
      content: '确定清空所有失效商品吗？',
      success: async (res) => {
        if (res.confirm) {
          try {
            await cartService.clearInvalidItems()
            this.setData({ invalidItems: [] })
            wx.showToast({ title: '清空成功', icon: 'success' })
          } catch (e) {
            // 如果批量删除API不存在，逐个删除
            try {
              for (const item of invalidItems) {
                await cartService.deleteCartItem(item.id)
              }
              this.setData({ invalidItems: [] })
              wx.showToast({ title: '清空成功', icon: 'success' })
            } catch (err) {
              wx.showToast({ title: '清空失败', icon: 'none' })
            }
          }
        }
      }
    })
  },

  // 切换失效商品区域显示
  toggleInvalidSection() {
    this.setData({ 
      showInvalidSection: !this.data.showInvalidSection 
    })
  },

  // 计算总价和选中数量
  calculateTotal() {
    const { cartItems } = this.data
    let totalPrice = 0
    let selectedCount = 0
    let allSelected = true
    let hasAvailable = false
    
    cartItems.forEach(item => {
      if (item.available !== false) {
        hasAvailable = true
        if (item.selected) {
          totalPrice += item.price * item.quantity
          selectedCount += item.quantity
        } else {
          allSelected = false
        }
      }
    })
    
    this.setData({
      totalPrice: totalPrice.toFixed(2),
      selectedCount,
      selectedAll: hasAvailable && allSelected
    })
    
    // 更新TabBar购物车角标
    this.updateCartBadge(selectedCount)
  },

  // 更新购物车角标
  updateCartBadge(count) {
    if (!featureSwitchStore.enableCommerce) {
      wx.removeTabBarBadge({ index: 2 })
      return
    }
    if (count > 0) {
      wx.setTabBarBadge({
        index: 2,
        text: count > 99 ? '99+' : String(count)
      })
    } else {
      wx.removeTabBarBadge({ index: 2 })
    }
  },

  // 去结算
  goToCheckout() {
    if (!featureSwitchStore.enableCommerce) return
    const selectedItems = this.data.cartItems.filter(
      item => item.selected && item.available !== false
    )
    
    if (selectedItems.length === 0) {
      wx.showToast({ title: '请选择商品', icon: 'none' })
      return
    }
    
    // 存储选中的购物车ID
    const cartIds = selectedItems.map(item => item.id).join(',')
    wx.navigateTo({ 
      url: `/packageOrder/pages/confirm/index?cart_ids=${cartIds}` 
    })
  },

  // 去登录
  goToLogin() {
    wx.navigateTo({ url: '/pages/login/index' })
  },

  // 去逛逛
  goShopping() {
    wx.switchTab({ url: '/pages/index/index' })
  },

  // 跳转商品详情
  goToProduct(e) {
    const { id } = e.currentTarget.dataset
    if (!id) return
    wx.navigateTo({ 
      url: `/packageGoods/pages/detail/index?id=${id}` 
    })
  },

  // 切换编辑模式
  toggleEditMode() {
    this.setData({ isEditing: !this.data.isEditing })
  },

  // 批量删除选中商品
  async batchDelete() {
    const selectedItems = this.data.cartItems.filter(item => item.selected)
    
    if (selectedItems.length === 0) {
      wx.showToast({ title: '请选择要删除的商品', icon: 'none' })
      return
    }
    
    wx.showModal({
      title: '提示',
      content: `确定删除选中的${selectedItems.length}件商品吗？`,
      success: async (res) => {
        if (res.confirm) {
          try {
            const ids = selectedItems.map(item => item.id)
            await cartService.batchDeleteCartItems(ids)
            
            const cartItems = this.data.cartItems.filter(item => !item.selected)
            this.setData({ cartItems })
            this.calculateTotal()
            wx.showToast({ title: '删除成功', icon: 'success' })
          } catch (e) {
            // 如果批量删除API不存在，逐个删除
            try {
              for (const item of selectedItems) {
                await cartService.deleteCartItem(item.id)
              }
              const cartItems = this.data.cartItems.filter(item => !item.selected)
              this.setData({ cartItems })
              this.calculateTotal()
              wx.showToast({ title: '删除成功', icon: 'success' })
            } catch (err) {
              wx.showToast({ title: '删除失败', icon: 'none' })
            }
          }
        }
      }
    })
  },

  // 滑动单元格打开时关闭其他
  onSwipeCellOpen(e) {
    const { index } = e.currentTarget.dataset
    // 关闭其他滑动单元格
    const swipeCells = this.selectAllComponents('.swipe-cell')
    swipeCells.forEach((cell, i) => {
      if (i !== index && cell.close) {
        cell.close()
      }
    })
  }
})
