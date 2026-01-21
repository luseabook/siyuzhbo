// store/index.js - MobX Store 入口
const { userStore } = require('./user')
const { cartStore } = require('./cart')
const { featureSwitchStore } = require('./featureSwitch')
const { shopStore } = require('./shop')

module.exports = {
  userStore,
  cartStore,
  featureSwitchStore,
  shopStore
}
