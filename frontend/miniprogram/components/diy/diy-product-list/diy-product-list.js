/**
 * DIY商品列表组件
 * 支持网格/列表/横向滚动等多种布局模式
 * 自动从后端加载商品数据
 */
const { get } = require('../../../services/request')

Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    // 商品列表配置
    config: {
      type: Object,
      value: {
        title: '',
        showMore: true,
        moreUrl: '',
        layout: 'grid', // grid | list | scroll | two
        columns: 2,
        products: [],
        productIds: [],
        categoryId: 0,
        source: 'auto', // auto | manual | category
        limit: 10,
        showPrice: true,
        showSales: true,
        showOriginalPrice: false
      }
    }
  },

  data: {
    // 格式化后的商品列表
    formattedProducts: [],
    loading: false,
    // 防止重复加载
    _loaded: false
  },

  lifetimes: {
    attached() {
      this.loadProducts()
    }
  },

  methods: {
    /**
     * 加载商品数据
     */
    async loadProducts() {
      const config = this.properties.config
      if (!config) return
      
      // 如果已有商品数据，直接格式化
      if (config.products && config.products.length > 0) {
        this.formatProducts(config.products)
        return
      }
      
      // 根据配置从后端加载商品
      this.setData({ loading: true })
      
      try {
        let products = []
        const limit = config.limit || 10
        
        // 正确的 API 路径是 /public/shop/products
        if (config.source === 'manual' && config.productIds && config.productIds.length > 0) {
          // 手动选择的商品
          const res = await get('/public/shop/products', { 
            ids: config.productIds.join(','),
            page_size: limit 
          })
          products = res.data?.list || res.list || res.data || []
        } else if (config.categoryId && config.categoryId > 0) {
          // 按分类加载
          const res = await get('/public/shop/products', { 
            category_id: config.categoryId,
            page_size: limit 
          })
          products = res.data?.list || res.list || res.data || []
        } else {
          // 自动加载热门/推荐商品
          const res = await get('/public/shop/products', { 
            page_size: limit,
            sort: 'sales_desc'
          })
          products = res.data?.list || res.list || res.data || []
        }
        
        this.formatProducts(products)
      } catch (e) {
        console.error('加载商品列表失败:', e)
        this.setData({ formattedProducts: [], loading: false })
      }
    },

    /**
     * 格式化商品数据
     */
    formatProducts(products) {
      if (!products || !Array.isArray(products)) {
        this.setData({ formattedProducts: [], loading: false })
        return
      }
      
      const formattedProducts = products.map(product => ({
        ...product,
        image: product.main_image || product.image || product.cover,
        priceInfo: this.formatPrice(product.price),
        originalPriceInfo: this.formatPrice(product.original_price || product.originalPrice)
      }))
      
      this.setData({ formattedProducts, loading: false })
    },

    /**
     * 格式化价格
     */
    formatPrice(price) {
      if (price === undefined || price === null) {
        return { integer: '0', decimal: '00' }
      }
      
      const priceStr = Number(price).toFixed(2)
      const [integer, decimal] = priceStr.split('.')
      
      return { integer, decimal }
    },

    /**
     * 格式化销量
     */
    formatSales(sales) {
      if (!sales) return '0'
      if (sales >= 10000) {
        return (sales / 10000).toFixed(1) + '万'
      }
      return String(sales)
    },

    /**
     * 点击更多
     */
    onMoreTap() {
      const { config } = this.properties
      
      // 只触发事件，由父组件处理跳转逻辑
      this.triggerEvent('more', { config })
    },

    /**
     * 点击商品
     */
    onProductTap(e) {
      const { product, index } = e.currentTarget.dataset
      
      // 只触发事件，由父组件处理跳转逻辑
      this.triggerEvent('producttap', { product, index })
    },

    /**
     * 图片加载完成
     */
    onImageLoad(e) {
      this.triggerEvent('imageload', e.detail)
    }
  }
})
