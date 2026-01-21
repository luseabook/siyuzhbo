/**
 * 表单验证工具
 */

// 手机号验证
export function isPhone(value: string): boolean {
  return /^1[3-9]\d{9}$/.test(value)
}

// 邮箱验证
export function isEmail(value: string): boolean {
  return /^[\w-]+(\.[\w-]+)*@[\w-]+(\.[\w-]+)+$/.test(value)
}

// 身份证验证
export function isIdCard(value: string): boolean {
  return /(^\d{15}$)|(^\d{18}$)|(^\d{17}(\d|X|x)$)/.test(value)
}

// 验证码验证（6位数字）
export function isVerifyCode(value: string): boolean {
  return /^\d{6}$/.test(value)
}

// 密码验证（6-20位，包含字母和数字）
export function isPassword(value: string): boolean {
  return /^(?=.*[A-Za-z])(?=.*\d)[A-Za-z\d]{6,20}$/.test(value)
}

// 用户名验证（4-16位，字母数字下划线）
export function isUsername(value: string): boolean {
  return /^[a-zA-Z0-9_]{4,16}$/.test(value)
}

// 金额验证（最多两位小数）
export function isAmount(value: string): boolean {
  return /^(([1-9]\d*)|\d)(\.\d{1,2})?$/.test(value)
}

// URL验证
export function isUrl(value: string): boolean {
  return /^(https?:\/\/)?([\da-z.-]+)\.([a-z.]{2,6})([/\w .-]*)*\/?$/.test(value)
}

// 非空验证
export function isEmpty(value: any): boolean {
  if (value === null || value === undefined) return true
  if (typeof value === 'string') return value.trim() === ''
  if (Array.isArray(value)) return value.length === 0
  if (typeof value === 'object') return Object.keys(value).length === 0
  return false
}

// 表单验证规则类型
export interface ValidateRule {
  required?: boolean
  message?: string
  validator?: (value: any) => boolean
  pattern?: RegExp
  min?: number
  max?: number
  type?: 'phone' | 'email' | 'idCard' | 'password' | 'amount' | 'url'
}

// 验证单个字段
export function validateField(value: any, rules: ValidateRule[]): string | null {
  for (const rule of rules) {
    // 必填验证
    if (rule.required && isEmpty(value)) {
      return rule.message || '此项为必填项'
    }
    
    // 如果值为空且非必填，跳过后续验证
    if (isEmpty(value)) continue
    
    // 类型验证
    if (rule.type) {
      const validators: Record<string, (v: string) => boolean> = {
        phone: isPhone,
        email: isEmail,
        idCard: isIdCard,
        password: isPassword,
        amount: isAmount,
        url: isUrl
      }
      if (validators[rule.type] && !validators[rule.type](value)) {
        return rule.message || `格式不正确`
      }
    }
    
    // 正则验证
    if (rule.pattern && !rule.pattern.test(value)) {
      return rule.message || '格式不正确'
    }
    
    // 长度验证
    if (typeof value === 'string') {
      if (rule.min !== undefined && value.length < rule.min) {
        return rule.message || `长度不能少于${rule.min}个字符`
      }
      if (rule.max !== undefined && value.length > rule.max) {
        return rule.message || `长度不能超过${rule.max}个字符`
      }
    }
    
    // 自定义验证
    if (rule.validator && !rule.validator(value)) {
      return rule.message || '验证失败'
    }
  }
  return null
}

// 验证表单
export function validateForm(
  data: Record<string, any>,
  rules: Record<string, ValidateRule[]>
): { valid: boolean; errors: Record<string, string> } {
  const errors: Record<string, string> = {}
  
  for (const field in rules) {
    const error = validateField(data[field], rules[field])
    if (error) {
      errors[field] = error
    }
  }
  
  return {
    valid: Object.keys(errors).length === 0,
    errors
  }
}

export default {
  isPhone,
  isEmail,
  isIdCard,
  isVerifyCode,
  isPassword,
  isUsername,
  isAmount,
  isUrl,
  isEmpty,
  validateField,
  validateForm
}
