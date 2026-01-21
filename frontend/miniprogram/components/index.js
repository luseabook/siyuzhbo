/**
 * 组件索引文件
 * 用于统一导出组件路径配置
 */

// 通用组件
export const commonComponents = {
  'custom-navbar': '/components/common/navbar/navbar',
  'custom-loading': '/components/common/loading/loading',
  'custom-empty': '/components/common/empty/empty',
  'custom-skeleton': '/components/common/skeleton/skeleton'
}

// 业务组件
export const businessComponents = {
  'product-card': '/components/business/product-card/product-card',
  'sku-selector': '/components/business/sku-selector/sku-selector',
  'coupon-card': '/components/business/coupon-card/coupon-card',
  'address-card': '/components/business/address-card/address-card'
}

// 所有组件
export const allComponents = {
  ...commonComponents,
  ...businessComponents
}

export default allComponents
