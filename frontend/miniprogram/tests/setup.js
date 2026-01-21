// tests/setup.js - Test setup with wx API mocks

// Mock wx global object
const mockStorage = new Map()

global.wx = {
  // Storage APIs
  getStorageSync: (key) => mockStorage.get(key) || '',
  setStorageSync: (key, value) => mockStorage.set(key, value),
  removeStorageSync: (key) => mockStorage.delete(key),
  clearStorageSync: () => mockStorage.clear(),
  getStorageInfoSync: () => ({
    keys: Array.from(mockStorage.keys()),
    currentSize: 0,
    limitSize: 10240
  }),

  // Request API (mock)
  request: (options) => {
    // This will be overridden in tests
    if (options.success) {
      options.success({ statusCode: 200, data: {} })
    }
  },

  // Navigation APIs
  navigateTo: (options) => {
    if (options.success) options.success()
  },
  switchTab: (options) => {
    if (options.success) options.success()
  },
  navigateBack: (options) => {
    if (options && options.success) options.success()
  },

  // UI APIs
  showToast: () => {},
  hideToast: () => {},
  showLoading: () => {},
  hideLoading: () => {},
  showModal: (options) => {
    if (options.success) options.success({ confirm: true })
  },

  // Login API
  login: (options) => {
    if (options.success) {
      options.success({ code: 'mock_code_123' })
    }
  },

  // Upload API
  uploadFile: (options) => {
    if (options.success) {
      options.success({ statusCode: 200, data: '{"url":"https://example.com/file.jpg"}' })
    }
  },

  // System info
  getSystemInfoSync: () => ({
    platform: 'devtools',
    statusBarHeight: 20,
    windowWidth: 375,
    windowHeight: 667
  }),

  getMenuButtonBoundingClientRect: () => ({
    top: 26,
    height: 32,
    width: 87,
    left: 281,
    right: 368,
    bottom: 58
  })
}

// Mock getCurrentPages
global.getCurrentPages = () => [
  { route: 'pages/index/index', options: {} }
]

// Mock getApp
global.getApp = () => ({
  globalData: {
    userInfo: null,
    isLoggedIn: false,
    token: '',
    promoterId: '',
    userId: ''
  }
})

// Mock __wxConfig for environment detection
global.__wxConfig = {
  envVersion: 'develop'
}

// Helper to reset storage between tests
global.resetMockStorage = () => {
  mockStorage.clear()
}

// Helper to set mock storage
global.setMockStorage = (key, value) => {
  mockStorage.set(key, value)
}

// Helper to get mock storage
global.getMockStorage = (key) => {
  return mockStorage.get(key)
}
