import type { AxiosRequestConfig } from 'axios'

import request, { del as baseDel, get as baseGet, post as basePost, put as basePut, requestWithConfig as baseRequestWithConfig, silentRequest as baseSilentRequest } from '@/api/request'

function withOperatorPrefix(url: string): string {
  if (!url) {
    return '/operator'
  }

  const normalized = url.startsWith('/') ? url : `/${url}`
  if (normalized.startsWith('/operator/')) {
    return normalized
  }
  return `/operator${normalized}`
}

function withOperatorConfig(config: AxiosRequestConfig): AxiosRequestConfig {
  return {
    ...config,
    url: withOperatorPrefix(config.url || ''),
  }
}

const operatorRequest = {
  ...request,
  get<T = any>(url: string, config?: AxiosRequestConfig) {
    return baseGet<T>(withOperatorPrefix(url), undefined, config)
  },
  post<T = any>(url: string, data?: unknown, config?: AxiosRequestConfig) {
    return basePost<T>(withOperatorPrefix(url), data, config)
  },
  put<T = any>(url: string, data?: unknown, config?: AxiosRequestConfig) {
    return basePut<T>(withOperatorPrefix(url), data, config)
  },
  delete<T = any>(url: string, config?: AxiosRequestConfig) {
    return baseDel<T>(withOperatorPrefix(url), config)
  },
  request<T = any>(config: AxiosRequestConfig) {
    return baseRequestWithConfig<T>(withOperatorConfig(config))
  },
}

export default operatorRequest

export function requestWithConfig<T = any>(config: AxiosRequestConfig): Promise<T> {
  return baseRequestWithConfig<T>(withOperatorConfig(config))
}

export function silentRequest<T = any>(config: AxiosRequestConfig): Promise<T> {
  return baseSilentRequest<T>(withOperatorConfig(config))
}

export function get<T = any>(
  url: string,
  params?: Record<string, unknown>,
  config?: AxiosRequestConfig
): Promise<T> {
  return baseGet<T>(withOperatorPrefix(url), params, config)
}

export function post<T = any>(
  url: string,
  data?: unknown,
  config?: AxiosRequestConfig
): Promise<T> {
  return basePost<T>(withOperatorPrefix(url), data, config)
}

export function put<T = any>(
  url: string,
  data?: unknown,
  config?: AxiosRequestConfig
): Promise<T> {
  return basePut<T>(withOperatorPrefix(url), data, config)
}

export function del<T = any>(
  url: string,
  config?: AxiosRequestConfig
): Promise<T> {
  return baseDel<T>(withOperatorPrefix(url), config)
}
