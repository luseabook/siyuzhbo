import { get, post } from '../utils/request'

// 推广员信息
export const getPromoterInfo = () => get('/user/promoter/info')

// 申请成为推广员
export const applyPromoter = (data: { name: string; phone: string; inviteCode?: string }) => 
  post('/user/promoter/apply', data)

// 佣金列表
export const getCommissionList = (params: { page?: number; pageSize?: number; status?: string }) => 
  get('/user/promoter/commissions', params)

// 团队列表
export const getTeamList = (params: { page?: number; pageSize?: number; level?: number }) => 
  get('/user/promoter/team', params)

// 生成推广海报
export const generatePoster = () => get('/user/promoter/poster')

// 获取分享链接
export const getShareLink = () => get('/user/promoter/share-link')

// 申请提现
export const applyWithdraw = (data: { amount: number }) => post('/user/promoter/withdraw', data)

// 提现记录
export const getWithdrawRecords = (params?: { page?: number; pageSize?: number }) => 
  get('/user/promoter/withdraws', params)

// 获取分销配置（用于判断是否开启分销）
export const getDistributionConfig = () => get('/distribution/config')
