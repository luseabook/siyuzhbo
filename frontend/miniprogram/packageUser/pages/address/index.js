// packageUser/pages/address/index.js - 地址管理页面
const app = getApp()
const userService = require('../../../services/user')

Page({
  data: {
    // 页面状态
    loading: true,
    refreshing: false,
    
    // 地址列表
    addressList: [],
    
    // 选择模式（从订单确认页进入时为true）
    selectMode: false,
    selectedAddressId: null, // 当前选中的地址ID
    
    // 编辑弹窗
    showEditPopup: false,
    editMode: 'add', // add | edit
    editingAddress: null,
    
    // 表单数据
    form: {
      name: '',
      phone: '',
      province: '',
      city: '',
      district: '',
      detail: '',
      is_default: false
    },
    
    // 地区选择器
    showAreaPicker: false,
    areaValue: '',
    
    // 提交状态
    submitting: false,
    
    // 删除确认
    showDeleteConfirm: false,
    deletingAddressId: null
  },

  onLoad(options) {
    // 检查是否为选择模式
    const selectMode = options.select === '1' || options.select === 'true'
    this.setData({ selectMode })
    
    this.loadAddressList()
  },

  onShow() {
    // 页面显示时刷新列表
    if (!this.data.loading) {
      this.loadAddressList()
    }
  },

  onPullDownRefresh() {
    this.setData({ refreshing: true })
    this.loadAddressList().finally(() => {
      wx.stopPullDownRefresh()
      this.setData({ refreshing: false })
    })
  },

  // 加载地址列表
  async loadAddressList() {
    this.setData({ loading: true })
    
    try {
      const addressList = await userService.getAddressList()
      
      // 确保返回数组
      const list = Array.isArray(addressList) ? addressList : ((addressList && addressList.data) || [])
      
      // 按默认地址排序
      list.sort((a, b) => {
        if (a.is_default && !b.is_default) return -1
        if (!a.is_default && b.is_default) return 1
        return 0
      })
      
      this.setData({ 
        addressList: list,
        loading: false 
      })
    } catch (e) {
      console.error('加载地址列表失败:', e)
      wx.showToast({ title: '加载失败', icon: 'none' })
      this.setData({ loading: false })
    }
  },

  // 选择地址（选择模式下）
  onSelectAddress(e) {
    const { address } = e.currentTarget.dataset
    
    if (this.data.selectMode && address) {
      // 更新选中状态
      this.setData({ selectedAddressId: address.id })
      
      // 存储选中的地址并返回
      wx.setStorageSync('selected_address', address)
      
      // 延迟返回，让用户看到选中效果
      setTimeout(() => {
        wx.navigateBack()
      }, 200)
    }
  },

  // 点击地址卡片
  onAddressTap(e) {
    const { address } = e.currentTarget.dataset
    
    if (this.data.selectMode) {
      this.onSelectAddress(e)
    } else {
      // 非选择模式下点击进入编辑
      this.openEditPopup('edit', address)
    }
  },

  // 编辑地址
  onEditAddress(e) {
    const { address } = e.currentTarget.dataset
    this.openEditPopup('edit', address)
  },

  // 打开新增/编辑弹窗
  openEditPopup(mode, address = null) {
    const form = address ? {
      name: address.name || address.receiver_name || '',
      phone: address.phone || address.receiver_phone || '',
      province: address.province || '',
      city: address.city || '',
      district: address.district || address.area || '',
      detail: address.detail || address.address || '',
      is_default: address.is_default || false
    } : {
      name: '',
      phone: '',
      province: '',
      city: '',
      district: '',
      detail: '',
      is_default: false
    }
    
    const areaValue = form.province ? `${form.province} ${form.city} ${form.district}`.trim() : ''
    
    this.setData({
      showEditPopup: true,
      editMode: mode,
      editingAddress: address,
      form,
      areaValue
    })
  },

  // 关闭编辑弹窗
  closeEditPopup() {
    this.setData({
      showEditPopup: false,
      editingAddress: null,
      form: {
        name: '',
        phone: '',
        province: '',
        city: '',
        district: '',
        detail: '',
        is_default: false
      },
      areaValue: ''
    })
  },

  // 表单输入处理
  onNameInput(e) {
    this.setData({ 'form.name': e.detail.value })
  },

  onPhoneInput(e) {
    this.setData({ 'form.phone': e.detail.value })
  },

  onDetailInput(e) {
    this.setData({ 'form.detail': e.detail.value })
  },

  onDefaultChange(e) {
    this.setData({ 'form.is_default': e.detail.value })
  },

  // 打开地区选择器（使用微信内置选择器）
  openAreaPicker() {
    wx.chooseLocation({
      success: (res) => {
        // 从选择的位置解析地址
        if (res.address) {
          this.parseAddress(res.address)
        }
      },
      fail: (err) => {
        // 如果位置选择失败，使用手动输入
        if (err.errMsg && !err.errMsg.includes('cancel')) {
          console.log('位置选择失败，使用手动输入')
        }
      }
    })
  },

  // 使用微信地址选择
  chooseWxAddress() {
    wx.chooseAddress({
      success: (res) => {
        // 如果弹窗未打开，先打开新增弹窗
        if (!this.data.showEditPopup) {
          this.openEditPopup('add')
        }
        
        // 延迟设置数据，确保弹窗已打开
        setTimeout(() => {
          this.setData({
            'form.name': res.userName,
            'form.phone': res.telNumber,
            'form.province': res.provinceName,
            'form.city': res.cityName,
            'form.district': res.countyName,
            'form.detail': res.detailInfo,
            areaValue: `${res.provinceName} ${res.cityName} ${res.countyName}`
          })
        }, 100)
      },
      fail: (err) => {
        if (err.errMsg && !err.errMsg.includes('cancel')) {
          wx.showToast({ title: '获取地址失败', icon: 'none' })
        }
      }
    })
  },

  // 解析地址字符串
  parseAddress(address) {
    // 简单解析，实际项目中可能需要更复杂的地址解析
    const provinces = ['北京', '天津', '上海', '重庆', '河北', '山西', '辽宁', '吉林', '黑龙江', 
      '江苏', '浙江', '安徽', '福建', '江西', '山东', '河南', '湖北', '湖南', '广东', '海南', 
      '四川', '贵州', '云南', '陕西', '甘肃', '青海', '台湾', '内蒙古', '广西', '西藏', 
      '宁夏', '新疆', '香港', '澳门']
    
    let province = ''
    let city = ''
    let district = ''
    let detail = address
    
    // 尝试匹配省份
    for (const p of provinces) {
      if (address.includes(p)) {
        province = p.endsWith('省') || p.endsWith('市') ? p : p + (p.length <= 2 ? '市' : '省')
        detail = address.replace(p, '').replace('省', '').replace('市', '')
        break
      }
    }
    
    this.setData({
      'form.province': province,
      'form.city': city,
      'form.district': district,
      'form.detail': detail.trim(),
      areaValue: province
    })
  },

  // 手动输入地区
  onAreaInput(e) {
    const value = e.detail.value
    this.setData({ areaValue: value })
    
    // 简单解析省市区
    const parts = value.split(/[\s,，]+/).filter(Boolean)
    if (parts.length >= 1) {
      this.setData({ 'form.province': parts[0] || '' })
    }
    if (parts.length >= 2) {
      this.setData({ 'form.city': parts[1] || '' })
    }
    if (parts.length >= 3) {
      this.setData({ 'form.district': parts[2] || '' })
    }
  },

  // 验证表单
  validateForm() {
    const { form, areaValue } = this.data
    
    if (!form.name || !form.name.trim()) {
      wx.showToast({ title: '请输入收货人姓名', icon: 'none' })
      return false
    }
    
    if (!form.phone || !form.phone.trim()) {
      wx.showToast({ title: '请输入手机号码', icon: 'none' })
      return false
    }
    
    // 验证手机号格式
    const phoneReg = /^1[3-9]\d{9}$/
    if (!phoneReg.test(form.phone.trim())) {
      wx.showToast({ title: '请输入正确的手机号码', icon: 'none' })
      return false
    }
    
    if (!areaValue || !areaValue.trim()) {
      wx.showToast({ title: '请选择所在地区', icon: 'none' })
      return false
    }
    
    if (!form.detail || !form.detail.trim()) {
      wx.showToast({ title: '请输入详细地址', icon: 'none' })
      return false
    }
    
    if (form.detail.trim().length < 5) {
      wx.showToast({ title: '详细地址至少5个字符', icon: 'none' })
      return false
    }
    
    return true
  },

  // 保存地址
  async saveAddress() {
    if (!this.validateForm()) {
      return
    }
    
    if (this.data.submitting) {
      return
    }
    
    this.setData({ submitting: true })
    
    try {
      const { form, editMode, editingAddress, areaValue } = this.data
      
      // 解析地区
      const areaParts = areaValue.split(/[\s,，]+/).filter(Boolean)
      
      const addressData = {
        name: form.name.trim(),
        phone: form.phone.trim(),
        province: areaParts[0] || form.province || '',
        city: areaParts[1] || form.city || '',
        district: areaParts[2] || form.district || '',
        detail: form.detail.trim(),
        is_default: form.is_default
      }
      
      if (editMode === 'add') {
        await userService.addAddress(addressData)
        wx.showToast({ title: '添加成功', icon: 'success' })
      } else {
        await userService.updateAddress(editingAddress.id, addressData)
        wx.showToast({ title: '保存成功', icon: 'success' })
      }
      
      this.closeEditPopup()
      this.loadAddressList()
      
    } catch (e) {
      console.error('保存地址失败:', e)
      wx.showToast({ title: e.message || '保存失败', icon: 'none' })
    } finally {
      this.setData({ submitting: false })
    }
  },

  // 删除地址
  onDeleteAddress(e) {
    const { address } = e.currentTarget.dataset
    
    this.setData({
      showDeleteConfirm: true,
      deletingAddressId: address.id
    })
  },

  // 确认删除
  async confirmDelete() {
    const { deletingAddressId } = this.data
    
    if (!deletingAddressId) {
      return
    }
    
    try {
      await userService.deleteAddress(deletingAddressId)
      wx.showToast({ title: '删除成功', icon: 'success' })
      
      this.setData({
        showDeleteConfirm: false,
        deletingAddressId: null
      })
      
      // 如果正在编辑这个地址，关闭编辑弹窗
      if (this.data.editingAddress && this.data.editingAddress.id === deletingAddressId) {
        this.closeEditPopup()
      }
      
      this.loadAddressList()
      
    } catch (e) {
      console.error('删除地址失败:', e)
      wx.showToast({ title: e.message || '删除失败', icon: 'none' })
    }
  },

  // 取消删除
  cancelDelete() {
    this.setData({
      showDeleteConfirm: false,
      deletingAddressId: null
    })
  },

  // 设置默认地址
  async setDefaultAddress(e) {
    const { address } = e.currentTarget.dataset
    
    if (address.is_default) {
      return
    }
    
    try {
      await userService.setDefaultAddress(address.id)
      wx.showToast({ title: '设置成功', icon: 'success' })
      this.loadAddressList()
    } catch (e) {
      console.error('设置默认地址失败:', e)
      wx.showToast({ title: e.message || '设置失败', icon: 'none' })
    }
  },

  // 新增地址
  addNewAddress() {
    this.openEditPopup('add')
  },

  // 从编辑弹窗中删除
  deleteFromEdit() {
    const { editingAddress } = this.data
    
    if (!editingAddress || !editingAddress.id) {
      return
    }
    
    this.setData({
      showDeleteConfirm: true,
      deletingAddressId: editingAddress.id
    })
  },

  // 滑动删除
  onSwipeDelete(e) {
    const { address } = e.currentTarget.dataset
    
    wx.showModal({
      title: '确认删除',
      content: '确定要删除这个地址吗？',
      confirmColor: '#ff4d4f',
      success: async (res) => {
        if (res.confirm) {
          try {
            await userService.deleteAddress(address.id)
            wx.showToast({ title: '删除成功', icon: 'success' })
            this.loadAddressList()
          } catch (e) {
            wx.showToast({ title: '删除失败', icon: 'none' })
          }
        }
      }
    })
  }
})
