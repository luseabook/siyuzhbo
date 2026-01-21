/**
 * SKU选择器组件
 * 支持多规格选择、库存判断、数量选择
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    // 是否显示
    show: {
      type: Boolean,
      value: false
    },
    // 商品数据
    product: {
      type: Object,
      value: {}
    },
    // 规格列表
    // 格式：[{ name: '颜色', values: ['红色', '蓝色'] }]
    specs: {
      type: Array,
      value: []
    },
    // SKU列表
    // 格式：[{ id: '1', spec_values: ['红色', 'S'], price: 99, stock: 10, image: '' }]
    skus: {
      type: Array,
      value: []
    },
    // 模式：cart | buy | both
    mode: {
      type: String,
      value: 'both'
    },
    // 默认数量
    defaultQuantity: {
      type: Number,
      value: 1
    }
  },

  data: {
    quantity: 1,
    selectedSpecs: {},      // 已选规格 { '颜色': '红色', '尺码': 'S' }
    selectedSku: null,      // 已选SKU
    selectedSpecText: '',   // 已选规格文本
    canSubmit: false,       // 是否可以提交
    maxQuantity: 1,         // 最大可购买数量
    processedSpecs: []      // 处理后的规格列表（用于渲染）
  },

  observers: {
    'show': function(show) {
      if (show) {
        this.initSelector()
      }
    }
  },

  methods: {
    /**
     * 初始化选择器
     */
    initSelector() {
      const { specs, skus, defaultQuantity } = this.properties
      
      // 初始化规格选项状态
      const processedSpecs = specs.map(spec => ({
        ...spec,
        values: spec.values.map(value => ({
          value,
          selected: false,
          disabled: false
        }))
      }))
      
      this.setData({
        processedSpecs: processedSpecs,
        selectedSpecs: {},
        selectedSku: null,
        selectedSpecText: '',
        quantity: defaultQuantity,
        canSubmit: false,
        maxQuantity: 1
      })
      
      // 如果只有一个SKU或没有规格，自动选中
      if (skus.length === 1 || specs.length === 0) {
        const sku = skus[0] || {
          id: this.properties.product.id,
          price: this.properties.product.price,
          stock: this.properties.product.stock,
          spec_values: []
        }
        this.autoSelectSingleSku(sku, processedSpecs)
      }
    },

    /**
     * 自动选中单一SKU
     */
    autoSelectSingleSku(sku, specs) {
      const selectedSpecs = {}
      specs.forEach((spec, index) => {
        if (sku.spec_values && sku.spec_values[index]) {
          selectedSpecs[spec.name] = sku.spec_values[index]
        }
      })
      
      const processedSpecs = specs.map(spec => ({
        ...spec,
        values: spec.values.map(item => ({
          ...item,
          selected: selectedSpecs[spec.name] === item.value
        }))
      }))
      
      this.setData({
        processedSpecs: processedSpecs,
        selectedSpecs,
        selectedSku: sku,
        selectedSpecText: Object.values(selectedSpecs).join(' / '),
        canSubmit: sku.stock > 0,
        maxQuantity: sku.stock
      })
    },

    /**
     * 规格点击事件
     */
    onSpecTap(e) {
      const { specName, value } = e.currentTarget.dataset
      const { selectedSpecs, processedSpecs } = this.data
      const { skus, specs } = this.properties
      
      // 更新选中状态
      const newSelectedSpecs = { ...selectedSpecs }
      if (newSelectedSpecs[specName] === value) {
        // 取消选中
        delete newSelectedSpecs[specName]
      } else {
        // 选中
        newSelectedSpecs[specName] = value
      }
      
      // 更新规格选项状态
      const newProcessedSpecs = processedSpecs.map(spec => ({
        ...spec,
        values: spec.values.map(item => ({
          ...item,
          selected: newSelectedSpecs[spec.name] === item.value,
          disabled: this.isSpecDisabled(spec.name, item.value, newSelectedSpecs, skus)
        }))
      }))
      
      // 查找匹配的SKU
      const selectedSku = this.findMatchingSku(newSelectedSpecs, skus)
      const selectedSpecText = Object.values(newSelectedSpecs).join(' / ')
      const allSpecsSelected = Object.keys(newSelectedSpecs).length === specs.length
      
      this.setData({
        processedSpecs: newProcessedSpecs,
        selectedSpecs: newSelectedSpecs,
        selectedSku,
        selectedSpecText,
        canSubmit: allSpecsSelected && selectedSku && selectedSku.stock > 0,
        maxQuantity: selectedSku ? selectedSku.stock : 1,
        quantity: selectedSku && this.data.quantity > selectedSku.stock ? selectedSku.stock : this.data.quantity
      })
    },

    /**
     * 判断规格是否禁用
     */
    isSpecDisabled(specName, value, selectedSpecs, skus) {
      // 构建测试选择
      const testSpecs = { ...selectedSpecs, [specName]: value }
      
      // 检查是否有匹配的SKU且有库存
      return !skus.some(sku => {
        const specValues = sku.spec_values || []
        const { specs } = this.properties
        
        // 检查所有已选规格是否匹配
        return Object.entries(testSpecs).every(([name, val]) => {
          const specIndex = specs.findIndex(s => s.name === name)
          return specIndex >= 0 && specValues[specIndex] === val
        }) && sku.stock > 0
      })
    },

    /**
     * 查找匹配的SKU
     */
    findMatchingSku(selectedSpecs, skus) {
      const { specs } = this.properties
      const specNames = specs.map(s => s.name)
      
      // 检查是否所有规格都已选择
      if (Object.keys(selectedSpecs).length !== specNames.length) {
        return null
      }
      
      // 构建规格值数组
      const specValues = specNames.map(name => selectedSpecs[name])
      
      // 查找匹配的SKU
      return skus.find(sku => {
        const skuSpecValues = sku.spec_values || []
        return specValues.every((val, index) => skuSpecValues[index] === val)
      })
    },

    /**
     * 数量变化事件
     */
    onQuantityChange(e) {
      this.setData({
        quantity: e.detail
      })
    },

    /**
     * 关闭弹窗
     */
    onClose() {
      this.triggerEvent('close')
    },

    /**
     * 加入购物车
     */
    onAddCart() {
      if (!this.data.canSubmit) return
      
      const { selectedSku, quantity, selectedSpecText } = this.data
      const { product } = this.properties
      
      this.triggerEvent('addCart', {
        product,
        sku: selectedSku,
        quantity,
        specText: selectedSpecText
      })
    },

    /**
     * 立即购买
     */
    onBuyNow() {
      console.log('[SKU Selector] onBuyNow called, canSubmit:', this.data.canSubmit)
      
      if (!this.data.canSubmit) {
        wx.showToast({ title: '请先选择规格', icon: 'none' })
        return
      }
      
      const { selectedSku, quantity, selectedSpecText } = this.data
      const { product } = this.properties
      
      console.log('[SKU Selector] Triggering buyNow event with:', {
        product: { id: product.id, name: product.name },
        sku: selectedSku,
        quantity,
        specText: selectedSpecText
      })
      
      this.triggerEvent('buyNow', {
        product,
        sku: selectedSku,
        quantity,
        specText: selectedSpecText
      })
    }
  }
})
