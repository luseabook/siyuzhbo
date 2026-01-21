// utils/pageMixin.js - 页面性能优化混入
// **Validates: Requirements 27.1, 27.2, 27.3, 27.4, 27.5**

const { 
  createSetDataOptimizer, 
  diffData, 
  diffList,
  performanceMonitor,
  preloadManager
} = require('./performance')

/**
 * 创建优化后的页面配置
 * @param {Object} pageConfig 原始页面配置
 * @returns {Object} 优化后的页面配置
 */
function createOptimizedPage(pageConfig) {
  const originalOnLoad = pageConfig.onLoad
  const originalOnUnload = pageConfig.onUnload
  const originalOnShow = pageConfig.onShow
  
  return {
    ...pageConfig,
    
    // 性能优化相关数据
    _setDataOptimizer: null,
    _performanceMarks: {},
    
    onLoad(options) {
      // 标记页面加载开始
      performanceMonitor.mark(`${this.route}_load_start`)
      
      // 初始化 setData 优化器
      this._setDataOptimizer = createSetDataOptimizer(this, {
        delay: 16,
        maxDelay: 100
      })
      
      // 调用原始 onLoad
      if (originalOnLoad) {
        originalOnLoad.call(this, options)
      }
    },
    
    onShow() {
      // 标记页面显示
      performanceMonitor.mark(`${this.route}_show`)
      
      // 调用原始 onShow
      if (originalOnShow) {
        originalOnShow.call(this)
      }
    },
    
    onUnload() {
      // 销毁优化器
      if (this._setDataOptimizer) {
        this._setDataOptimizer.destroy()
        this._setDataOptimizer = null
      }
      
      // 调用原始 onUnload
      if (originalOnUnload) {
        originalOnUnload.call(this)
      }
    },
    
    /**
     * 优化的 setData 方法
     * 自动批量合并多次调用
     * @param {Object} data 要设置的数据
     * @param {Function} callback 回调函数
     */
    setDataOptimized(data, callback) {
      if (this._setDataOptimizer) {
        this._setDataOptimizer.set(data, callback)
      } else {
        this.setData(data, callback)
      }
    },
    
    /**
     * 差量更新数据
     * 只更新变化的字段
     * @param {Object} newData 新数据
     * @param {string} dataKey 数据键名
     * @param {Function} callback 回调函数
     */
    setDataDiff(newData, dataKey, callback) {
      const oldData = this.data[dataKey]
      const diff = diffData(oldData, newData, dataKey)
      
      if (Object.keys(diff).length > 0) {
        this.setData(diff, callback)
      } else if (callback) {
        callback()
      }
    },
    
    /**
     * 列表差量更新
     * @param {Array} newList 新列表
     * @param {string} listKey 列表键名
     * @param {string} keyField 唯一标识字段
     * @param {Function} callback 回调函数
     */
    setListDiff(newList, listKey, keyField = 'id', callback) {
      const oldList = this.data[listKey]
      const diff = diffList(listKey, oldList, newList, keyField)
      
      if (Object.keys(diff).length > 0) {
        this.setData(diff, callback)
      } else if (callback) {
        callback()
      }
    },
    
    /**
     * 追加列表数据
     * 用于无限滚动加载
     * @param {Array} newItems 新数据项
     * @param {string} listKey 列表键名
     * @param {Function} callback 回调函数
     */
    appendList(newItems, listKey, callback) {
      if (!newItems || newItems.length === 0) {
        callback && callback()
        return
      }
      
      const oldList = this.data[listKey] || []
      const startIndex = oldList.length
      
      // 使用路径更新，避免传输整个列表
      const updates = {}
      newItems.forEach((item, index) => {
        updates[`${listKey}[${startIndex + index}]`] = item
      })
      
      this.setData(updates, callback)
    },
    
    /**
     * 更新列表中的单个项
     * @param {number} index 索引
     * @param {Object} item 新数据
     * @param {string} listKey 列表键名
     * @param {Function} callback 回调函数
     */
    updateListItem(index, item, listKey, callback) {
      this.setData({
        [`${listKey}[${index}]`]: item
      }, callback)
    },
    
    /**
     * 删除列表中的项
     * @param {number} index 索引
     * @param {string} listKey 列表键名
     * @param {Function} callback 回调函数
     */
    removeListItem(index, listKey, callback) {
      const list = this.data[listKey]
      if (!list || index < 0 || index >= list.length) {
        callback && callback()
        return
      }
      
      const newList = [...list]
      newList.splice(index, 1)
      
      this.setData({
        [listKey]: newList
      }, callback)
    },
    
    /**
     * 获取预加载的数据
     * @param {string} key 缓存键
     * @returns {any} 缓存数据或null
     */
    getPreloadedData(key) {
      return preloadManager.get(key)
    },
    
    /**
     * 标记性能时间点
     * @param {string} name 标记名称
     */
    markPerformance(name) {
      performanceMonitor.mark(`${this.route}_${name}`)
    },
    
    /**
     * 测量性能
     * @param {string} name 测量名称
     * @param {string} startMark 开始标记
     * @param {string} endMark 结束标记
     * @returns {number} 耗时
     */
    measurePerformance(name, startMark, endMark) {
      const prefix = this.route + '_'
      return performanceMonitor.measure(
        name,
        prefix + startMark,
        endMark ? prefix + endMark : undefined
      )
    }
  }
}

/**
 * 创建优化后的组件配置
 * @param {Object} componentConfig 原始组件配置
 * @returns {Object} 优化后的组件配置
 */
function createOptimizedComponent(componentConfig) {
  const originalAttached = (componentConfig.lifetimes && componentConfig.lifetimes.attached) || componentConfig.attached
  const originalDetached = (componentConfig.lifetimes && componentConfig.lifetimes.detached) || componentConfig.detached
  
  const lifetimes = {
    ...(componentConfig.lifetimes || {}),
    
    attached() {
      // 初始化 setData 优化器
      this._setDataOptimizer = createSetDataOptimizer(this, {
        delay: 16,
        maxDelay: 50
      })
      
      // 调用原始 attached
      if (originalAttached) {
        originalAttached.call(this)
      }
    },
    
    detached() {
      // 销毁优化器
      if (this._setDataOptimizer) {
        this._setDataOptimizer.destroy()
        this._setDataOptimizer = null
      }
      
      // 调用原始 detached
      if (originalDetached) {
        originalDetached.call(this)
      }
    }
  }
  
  return {
    ...componentConfig,
    lifetimes,
    
    // 性能优化相关数据
    _setDataOptimizer: null,
    
    methods: {
      ...(componentConfig.methods || {}),
      
      /**
       * 优化的 setData 方法
       */
      setDataOptimized(data, callback) {
        if (this._setDataOptimizer) {
          this._setDataOptimizer.set(data, callback)
        } else {
          this.setData(data, callback)
        }
      },
      
      /**
       * 差量更新数据
       */
      setDataDiff(newData, dataKey, callback) {
        const oldData = this.data[dataKey]
        const diff = diffData(oldData, newData, dataKey)
        
        if (Object.keys(diff).length > 0) {
          this.setData(diff, callback)
        } else if (callback) {
          callback()
        }
      }
    }
  }
}

module.exports = {
  createOptimizedPage,
  createOptimizedComponent
}
