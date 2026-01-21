/**
 * 历史管理器 - 实现撤销/重做功能
 * Requirements: 8.1-8.6
 * 
 * Property 10: History Stack Growth on Edit - 每次编辑操作后历史栈大小增加1
 * Property 11: Undo Restores Previous State - 撤销恢复到上一个状态
 * Property 12: Redo Restores Next State - 重做恢复到下一个状态
 * Property 13: Empty Undo Stack Disables Undo - 空撤销栈时禁用撤销
 * Property 14: Empty Redo Stack Disables Redo - 空重做栈时禁用重做
 * Property 15: New Operation Clears Redo Stack - 新操作清空重做栈
 */

import type { DIYComponent, PageSettings } from './components/types'

/**
 * 历史状态接口
 */
export interface HistoryState {
  /** 组件列表 */
  components: DIYComponent[]
  /** 页面设置 */
  pageSettings: PageSettings
  /** 时间戳 */
  timestamp: number
}

/**
 * 深拷贝函数
 */
function deepClone<T>(obj: T): T {
  return JSON.parse(JSON.stringify(obj))
}

/**
 * 历史管理器类
 * 管理编辑器的撤销/重做操作历史
 */
export class HistoryManager {
  /** 撤销栈 */
  private undoStack: HistoryState[] = []
  /** 重做栈 */
  private redoStack: HistoryState[] = []
  /** 最大历史记录数量 */
  private maxHistory: number

  /**
   * 构造函数
   * @param maxHistory 最大历史记录数量，默认50条
   */
  constructor(maxHistory: number = 50) {
    this.maxHistory = maxHistory
  }

  /**
   * 记录操作到历史栈
   * Requirements: 8.1 - 将操作记录到历史栈中
   * Requirements: 8.6 - 新操作清空重做栈
   * 
   * @param state 当前状态
   */
  push(state: HistoryState): void {
    // 深拷贝状态以避免引用问题
    const clonedState = deepClone(state)
    
    // 添加到撤销栈
    this.undoStack.push(clonedState)
    
    // 如果超过最大历史记录数量，移除最旧的记录
    if (this.undoStack.length > this.maxHistory) {
      this.undoStack.shift()
    }
    
    // 新操作清空重做栈 (Property 15)
    this.redoStack = []
  }

  /**
   * 撤销操作
   * Requirements: 8.2 - 恢复到上一个操作状态
   * 
   * @returns 上一个状态，如果撤销栈为空则返回 null
   */
  undo(): HistoryState | null {
    if (!this.canUndo()) {
      return null
    }
    
    // 从撤销栈弹出当前状态
    const currentState = this.undoStack.pop()!
    
    // 将当前状态推入重做栈
    this.redoStack.push(currentState)
    
    // 返回上一个状态（撤销栈顶部的状态）
    if (this.undoStack.length > 0) {
      return deepClone(this.undoStack[this.undoStack.length - 1])
    }
    
    return null
  }

  /**
   * 重做操作
   * Requirements: 8.3 - 恢复到下一个操作状态
   * 
   * @returns 下一个状态，如果重做栈为空则返回 null
   */
  redo(): HistoryState | null {
    if (!this.canRedo()) {
      return null
    }
    
    // 从重做栈弹出状态
    const nextState = this.redoStack.pop()!
    
    // 将状态推回撤销栈
    this.undoStack.push(nextState)
    
    // 返回恢复的状态
    return deepClone(nextState)
  }

  /**
   * 检查是否可以撤销
   * Requirements: 8.4 - 撤销栈为空时禁用撤销
   * 
   * @returns 是否可以撤销
   */
  canUndo(): boolean {
    // 需要至少有2个状态才能撤销（当前状态和上一个状态）
    return this.undoStack.length > 1
  }

  /**
   * 检查是否可以重做
   * Requirements: 8.5 - 重做栈为空时禁用重做
   * 
   * @returns 是否可以重做
   */
  canRedo(): boolean {
    return this.redoStack.length > 0
  }

  /**
   * 清空历史记录
   */
  clear(): void {
    this.undoStack = []
    this.redoStack = []
  }

  /**
   * 获取撤销栈大小
   * @returns 撤销栈中的状态数量
   */
  getUndoStackSize(): number {
    return this.undoStack.length
  }

  /**
   * 获取重做栈大小
   * @returns 重做栈中的状态数量
   */
  getRedoStackSize(): number {
    return this.redoStack.length
  }

  /**
   * 获取当前状态
   * @returns 当前状态，如果栈为空则返回 null
   */
  getCurrentState(): HistoryState | null {
    if (this.undoStack.length === 0) {
      return null
    }
    return deepClone(this.undoStack[this.undoStack.length - 1])
  }
}

export default HistoryManager
