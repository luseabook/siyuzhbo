import { post } from '../utils/request'

// 发送验证码
export const sendVerificationCode = (phone: string) => post('/auth/send-code', { phone })

// 手机号+验证码登录
export const loginByPhone = (phone: string, code: string) => post('/auth/login', { phone, code })

// 微信登录参数
export interface WxLoginParams {
  code: string           // 微信登录code
  phone_code?: string    // 手机号code（小程序获取手机号）
  source?: 'miniprogram' | 'wechat' | 'h5' | 'mp'  // 来源
}

// 微信登录
export const loginByWechat = (params: WxLoginParams) => post('/auth/wx-login', params)

// 小程序登录（仅openid）
export const loginByMiniProgram = (code: string) => post('/auth/wx-login', { code, source: 'miniprogram' })

// 小程序手机号快捷登录
export const loginByMiniProgramPhone = (code: string, phoneCode: string) => 
  post('/auth/wx-login', { code, phone_code: phoneCode, source: 'miniprogram' })

// H5微信公众号登录
export const loginByWechatH5 = (code: string) => post('/auth/wx-login', { code, source: 'wechat' })
