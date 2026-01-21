/**
 * 表单错误处理 composable - Tenant Web
 * 
 * 功能：
 * - 表单验证错误处理
 * - API错误映射到表单字段
 * - 错误状态管理
 */

import { ref, reactive, computed } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import {
  ApiError,
  ValidationError,
  ErrorCode,
  showError,
  showValidationErrors,
} from '@/utils/error'

// ============ 类型定义 ============

/**
 * 表单错误状态
 */
export interface FormErrorState {
  /** 是否有错误 */
  hasError: boolean
  /** 全局错误消息 */
  globalError: string | null
  /** 字段错误 */
  fieldErrors: Record<string, string[]>
}

/**
 * 表单错误处理选项
 */
export interface UseFormErrorOptions {
  /** 是否自动显示错误 */
  autoShow?: boolean
  /** 是否自动滚动到错误字段 */
  autoScroll?: boolean
  /** 字段名映射（API字段名 -> 表单字段名） */
  fieldMapping?: Record<string, string>
}

// ============ Composable ============

/**
 * 表单错误处理 composable
 */
export function useFormError(options: UseFormErrorOptions = {}) {
  const {
    autoShow = true,
    autoScroll = true,
    fieldMapping = {},
  } = options

  // 错误状态
  const globalError = ref<string | null>(null)
  const fieldErrors = reactive<Record<string, string[]>>({})

  // 计算属性
  const hasError = computed(() => 
    globalError.value !== null || Object.keys(fieldErrors).length > 0
  )

  const errorState = computed<FormErrorState>(() => ({
    hasError: hasError.value,
    globalError: globalError.value,
    fieldErrors: { ...fieldErrors },
  }))

  /**
   * 清除所有错误
   */
  function clearErrors() {
    globalError.value = null
    Object.keys(fieldErrors).forEach(key => {
      delete fieldErrors[key]
    })
  }

  /**
   * 清除指定字段错误
   */
  function clearFieldError(field: string) {
    delete fieldErrors[field]
  }

  /**
   * 设置全局错误
   */
  function setGlobalError(message: string) {
    globalError.value = message
    if (autoShow) {
      showError(message)
    }
  }

  /**
   * 设置字段错误
   */
  function setFieldError(field: string, messages: string | string[]) {
    const msgs = Array.isArray(messages) ? messages : [messages]
    fieldErrors[field] = msgs
  }

  /**
   * 设置多个字段错误
   */
  function setFieldErrors(errors: Record<string, string[]>) {
    Object.entries(errors).forEach(([field, messages]) => {
      // 应用字段名映射
      const mappedField = fieldMapping[field] || field
      fieldErrors[mappedField] = messages
    })
    
    if (autoShow && Object.keys(errors).length > 0) {
      showValidationErrors(errors)
    }
  }

  /**
   * 处理API错误
   */
  function handleApiError(error: unknown, formRef?: FormInstance) {
    clearErrors()

    if (error instanceof ValidationError) {
      // 验证错误 - 设置字段错误
      setFieldErrors(error.fields)
      
      // 滚动到第一个错误字段
      if (autoScroll && formRef) {
        scrollToFirstError(formRef)
      }
    } else if (error instanceof ApiError) {
      if (error.code === ErrorCode.VALIDATION_ERROR && error.details) {
        // API返回的验证错误
        setFieldErrors(error.details)
        
        if (autoScroll && formRef) {
          scrollToFirstError(formRef)
        }
      } else {
        // 其他API错误 - 设置全局错误
        setGlobalError(error.message)
      }
    } else if (error instanceof Error) {
      setGlobalError(error.message)
    } else {
      setGlobalError('未知错误')
    }
  }

  /**
   * 滚动到第一个错误字段
   */
  function scrollToFirstError(formRef: FormInstance) {
    const firstErrorField = Object.keys(fieldErrors)[0]
    if (firstErrorField) {
      formRef.scrollToField?.(firstErrorField)
    }
  }

  /**
   * 获取字段错误消息
   */
  function getFieldError(field: string): string | undefined {
    return fieldErrors[field]?.[0]
  }

  /**
   * 检查字段是否有错误
   */
  function hasFieldError(field: string): boolean {
    return !!fieldErrors[field]?.length
  }

  /**
   * 创建表单验证规则（带错误清除）
   * 注意：此函数简化了规则处理，主要用于在字段变化时清除API错误
   */
  function createRulesWithClear(rules: FormRules): FormRules {
    // 直接返回原始规则，错误清除通过其他方式处理
    return rules
  }

  /**
   * 表单提交包装器
   */
  async function withFormSubmit<T>(
    formRef: FormInstance | undefined,
    submitFn: () => Promise<T>
  ): Promise<T | undefined> {
    clearErrors()

    // 表单验证
    if (formRef) {
      try {
        await formRef.validate()
      } catch {
        return undefined
      }
    }

    // 执行提交
    try {
      return await submitFn()
    } catch (error) {
      handleApiError(error, formRef)
      throw error
    }
  }

  return {
    // 状态
    globalError,
    fieldErrors,
    hasError,
    errorState,

    // 方法
    clearErrors,
    clearFieldError,
    setGlobalError,
    setFieldError,
    setFieldErrors,
    handleApiError,
    getFieldError,
    hasFieldError,
    createRulesWithClear,
    withFormSubmit,
  }
}

export default useFormError
