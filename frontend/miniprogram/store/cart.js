// store/cart.js - 购物车状态管理
const { observable, action } = require('mobx-miniprogram')

const cartStore = observable({
  // 状态
  items: [],
  loading: false,

  // 计算属性
  get count() {
    return this.items.reduce((sum, item) => {
      if (item.available !== false) {
        return sum + item.quantity
      }
      return sum
    }, 0)
  },

  get selectedItems() {
    return this.items.filter(item => item.selected && item.available !== false)
  },

  get selectedCount() {
    return this.selectedItems.reduce((sum, item) => sum + item.quantity, 0)
  },

  get totalPrice() {
    return this.selectedItems.reduce((sum, item) => {
      return sum + item.price * item.quantity
    }, 0)
  },

  get isAllSelected() {
    const availableItems = this.items.filter(item => item.available !== false)
    if (availableItems.length === 0) return false
    return availableItems.every(item => item.selected)
  },

  // Actions
  setItems: action(function(items) {
    this.items = items.map(item => ({
      ...item,
      selected: item.available !== false
    }))
  }),

  setLoading: action(function(loading) {
    this.loading = loading
  }),

  toggleSelect: action(function(index) {
    if (this.items[index].available === false) return
    this.items[index].selected = !this.items[index].selected
  }),

  toggleSelectAll: action(function() {
    const newState = !this.isAllSelected
    this.items.forEach(item => {
      if (item.available !== false) {
        item.selected = newState
      }
    })
  }),

  updateQuantity: action(function(index, quantity) {
    if (quantity > 0 && quantity <= this.items[index].stock) {
      this.items[index].quantity = quantity
    }
  }),

  removeItem: action(function(index) {
    this.items.splice(index, 1)
  }),

  clear: action(function() {
    this.items = []
  })
})

module.exports = { cartStore }
