// utils/validate.js - 验证工具函数

/**
 * 验证手机号
 * @param {string} phone 手机号
 */
function isPhone(phone) {
  return /^1[3-9]\d{9}$/.test(phone)
}

/**
 * 验证邮箱
 * @param {string} email 邮箱
 */
function isEmail(email) {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)
}

/**
 * 验证身份证号
 * @param {string} idCard 身份证号
 */
function isIdCard(idCard) {
  return /^[1-9]\d{5}(18|19|20)\d{2}(0[1-9]|1[0-2])(0[1-9]|[12]\d|3[01])\d{3}[\dXx]$/.test(idCard)
}

/**
 * 验证URL
 * @param {string} url URL
 */
function isUrl(url) {
  return /^https?:\/\/.+/.test(url)
}

/**
 * 验证是否为空
 * @param {any} value 值
 */
function isEmpty(value) {
  if (value === null || value === undefined) return true
  if (typeof value === 'string') return value.trim() === ''
  if (Array.isArray(value)) return value.length === 0
  if (typeof value === 'object') return Object.keys(value).length === 0
  return false
}

/**
 * 验证是否为数字
 * @param {any} value 值
 */
function isNumber(value) {
  return typeof value === 'number' && !isNaN(value)
}

/**
 * 验证是否为正整数
 * @param {any} value 值
 */
function isPositiveInteger(value) {
  return Number.isInteger(value) && value > 0
}

/**
 * 验证金额（最多两位小数）
 * @param {string|number} amount 金额
 */
function isValidAmount(amount) {
  return /^\d+(\.\d{1,2})?$/.test(String(amount))
}

/**
 * 验证密码强度
 * @param {string} password 密码
 * @returns {Object} { valid: boolean, level: 'weak'|'medium'|'strong', message: string }
 */
function checkPasswordStrength(password) {
  if (!password || password.length < 6) {
    return { valid: false, level: 'weak', message: '密码长度至少6位' }
  }
  
  let score = 0
  if (password.length >= 8) score++
  if (/[a-z]/.test(password)) score++
  if (/[A-Z]/.test(password)) score++
  if (/\d/.test(password)) score++
  if (/[!@#$%^&*(),.?":{}|<>]/.test(password)) score++
  
  if (score <= 2) {
    return { valid: true, level: 'weak', message: '密码强度较弱' }
  }
  if (score <= 3) {
    return { valid: true, level: 'medium', message: '密码强度中等' }
  }
  return { valid: true, level: 'strong', message: '密码强度较强' }
}

/**
 * 表单验证
 * @param {Object} data 表单数据
 * @param {Array} rules 验证规则
 * @returns {Object} { valid: boolean, errors: Object }
 */
function validateForm(data, rules) {
  const errors = {}
  
  for (const rule of rules) {
    const { field, required, type, min, max, pattern, message } = rule
    const value = data[field]
    
    // 必填验证
    if (required && isEmpty(value)) {
      errors[field] = message || `${field}不能为空`
      continue
    }
    
    // 如果非必填且为空，跳过后续验证
    if (!required && isEmpty(value)) continue
    
    // 类型验证
    if (type === 'phone' && !isPhone(value)) {
      errors[field] = message || '请输入正确的手机号'
      continue
    }
    
    if (type === 'email' && !isEmail(value)) {
      errors[field] = message || '请输入正确的邮箱'
      continue
    }
    
    if (type === 'number' && !isNumber(Number(value))) {
      errors[field] = message || '请输入数字'
      continue
    }
    
    // 长度验证
    if (min !== undefined && String(value).length < min) {
      errors[field] = message || `长度不能少于${min}个字符`
      continue
    }
    
    if (max !== undefined && String(value).length > max) {
      errors[field] = message || `长度不能超过${max}个字符`
      continue
    }
    
    // 正则验证
    if (pattern && !pattern.test(value)) {
      errors[field] = message || '格式不正确'
    }
  }
  
  return {
    valid: Object.keys(errors).length === 0,
    errors
  }
}

module.exports = {
  isPhone,
  isEmail,
  isIdCard,
  isUrl,
  isEmpty,
  isNumber,
  isPositiveInteger,
  isValidAmount,
  checkPasswordStrength,
  validateForm
}
