/**
 * RTC Components for Live Room (观众端)
 * 
 * Components:
 * - RTCApplyButton: 连麦申请按钮，显示在直播间右侧
 * - RTCApplyPopup: 申请连麦弹窗，包含本地预览和邀请码输入
 * - RTCWaitingPopup: 等待审核弹窗，显示等待状态和倒计时
 * - RTCControlPopup: 连麦控制面板，用于控制摄像头/麦克风
 * 
 * Requirements: 5.1, 5.2, 5.3, 6.1, 7.1, 7.2, 7.3
 */

export { default as RTCApplyButton } from './RTCApplyButton.vue'
export { default as RTCApplyPopup } from './RTCApplyPopup.vue'
export { default as RTCWaitingPopup } from './RTCWaitingPopup.vue'
export { default as RTCControlPopup } from './RTCControlPopup.vue'
