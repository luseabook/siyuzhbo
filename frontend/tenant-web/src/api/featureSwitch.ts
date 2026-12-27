import request from './request'

// Types
export interface FeatureSwitch {
  id: string
  tenant_id: string
  review_mode: boolean           // 审核模式开关
  enable_live: boolean           // 直播功能开关
  enable_commerce: boolean       // 下单/支付入口开关
  enable_distribution: boolean   // 分销功能开关
  enable_coupon: boolean         // 优惠券功能开关
  enable_red_packet: boolean     // 红包功能开关
  enable_seckill: boolean        // 秒杀功能开关
  enable_combination: boolean    // 拼团功能开关
  enable_bargain: boolean        // 砍价功能开关
  enable_integral: boolean       // 积分商城开关
  enable_lottery: boolean        // 抽奖功能开关
  enable_promotion: boolean      // 促销活动开关
  enable_newcomer: boolean       // 新人专享开关
  enable_customer_service: boolean // 客服功能开关
  enable_feedback: boolean       // 反馈功能开关
  created_at: string
  updated_at: string
}

export interface UpdateFeatureSwitchRequest {
  review_mode?: boolean
  enable_live?: boolean
  enable_commerce?: boolean
  enable_distribution?: boolean
  enable_coupon?: boolean
  enable_red_packet?: boolean
  enable_seckill?: boolean
  enable_combination?: boolean
  enable_bargain?: boolean
  enable_integral?: boolean
  enable_lottery?: boolean
  enable_promotion?: boolean
  enable_newcomer?: boolean
  enable_customer_service?: boolean
  enable_feedback?: boolean
}

export interface FeatureSwitchResponse {
  config: FeatureSwitch
}

// API functions

/**
 * Get feature switch config
 * GET /api/v1/operator/feature-switch
 * Requirements 16.6: Return current review mode status and feature switch list
 */
export function getFeatureSwitchConfig(): Promise<FeatureSwitchResponse> {
  return request.get('/operator/feature-switch')
}

/**
 * Update feature switch config
 * PUT /api/v1/operator/feature-switch
 * Requirements 16.1, 16.5, 16.7: Update feature switch configuration
 */
export function updateFeatureSwitchConfig(data: UpdateFeatureSwitchRequest): Promise<FeatureSwitchResponse> {
  return request.put('/operator/feature-switch', data)
}
