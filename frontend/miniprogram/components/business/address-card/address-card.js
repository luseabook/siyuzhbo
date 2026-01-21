/**
 * 地址卡片组件
 * 支持展示、选择、编辑等功能
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    // 地址数据
    address: {
      type: Object,
      value: {}
    },
    // 是否可选择
    selectable: {
      type: Boolean,
      value: false
    },
    // 是否选中
    selected: {
      type: Boolean,
      value: false
    },
    // 是否显示操作按钮
    showAction: {
      type: Boolean,
      value: true
    },
    // 是否显示右箭头
    showArrow: {
      type: Boolean,
      value: false
    }
  },

  data: {
    formatPhone: '',
    fullAddress: ''
  },

  observers: {
    'address': function(address) {
      if (address) {
        this.formatAddressInfo(address)
      }
    }
  },

  lifetimes: {
    attached() {
      if (this.properties.address) {
        this.formatAddressInfo(this.properties.address)
      }
    }
  },

  methods: {
    /**
     * 格式化地址信息
     */
    formatAddressInfo(address) {
      // 格式化手机号（中间4位用*号代替）
      const phone = address.phone || address.receiver_phone || ''
      const formatPhone = phone.length === 11 
        ? phone.replace(/(\d{3})\d{4}(\d{4})/, '$1****$2')
        : phone
      
      // 拼接完整地址
      const province = address.province || ''
      const city = address.city || ''
      const district = address.district || address.area || ''
      const detail = address.detail || address.address || ''
      
      // 去重处理（有些地址省市区可能重复）
      let fullAddress = ''
      if (province && !city.startsWith(province)) {
        fullAddress += province
      }
      if (city && city !== province) {
        fullAddress += city
      }
      if (district && district !== city) {
        fullAddress += district
      }
      fullAddress += detail
      
      this.setData({
        formatPhone,
        fullAddress
      })
    },

    /**
     * 卡片点击事件
     */
    onTap() {
      const { address, selectable } = this.properties
      
      if (selectable) {
        this.triggerEvent('select', { address })
      } else {
        this.triggerEvent('tap', { address })
      }
    },

    /**
     * 编辑按钮点击事件
     */
    onEdit() {
      const { address } = this.properties
      this.triggerEvent('edit', { address })
    }
  }
})
