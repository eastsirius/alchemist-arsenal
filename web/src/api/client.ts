import axios, { type AxiosError, type AxiosRequestConfig, type AxiosResponse } from 'axios'

export type AuthMode = 'cookie' | 'bearer' | 'fnos'

export function appBase(): string {
  const injected = window.__ARSENAL_BASE__
  if (injected) {
    return injected.endsWith('/') ? injected : `${injected}/`
  }
  const base = document.querySelector('base')?.getAttribute('href') || '/'
  return base.endsWith('/') ? base : `${base}/`
}

export const api = axios.create({
  baseURL: `${appBase()}api/v1`,
  withCredentials: true,
  timeout: 20000,
})

let authMode: AuthMode = 'cookie'
let tokenGetter: () => string | null = () => null
let unauthorizedHandler: (() => void) | null = null
let unauthorizedFired = false

export function configureApi(options: {
  baseUrl?: string
  mode: AuthMode
  getToken?: () => string | null
  onUnauthorized?: () => void
}) {
  authMode = options.mode
  if (options.baseUrl !== undefined) {
    api.defaults.baseURL = options.baseUrl
  }
  api.defaults.withCredentials = options.mode !== 'bearer'
  tokenGetter = options.getToken ?? (() => null)
  unauthorizedHandler = options.onUnauthorized ?? null
  unauthorizedFired = false
}

export function resetApi() {
  authMode = 'cookie'
  api.defaults.baseURL = `${appBase()}api/v1`
  api.defaults.withCredentials = true
  tokenGetter = () => null
  unauthorizedHandler = null
  unauthorizedFired = false
}

export function isBearerMode(): boolean {
  return authMode === 'bearer'
}

export function isFnOSMode(): boolean {
  return authMode === 'fnos'
}

export function needsAuthenticatedAssetFetch(): boolean {
  return authMode === 'bearer' || authMode === 'fnos'
}

export function apiBase(): string {
  return api.defaults.baseURL || `${appBase()}api/v1`
}

function readCookie(name: string): string | null {
  const match = document.cookie.match(new RegExp(`(?:^|; )${name}=([^;]*)`))
  return match ? decodeURIComponent(match[1]) : null
}

api.interceptors.request.use((config) => {
  if (authMode === 'bearer') {
    const token = tokenGetter()
    if (token) {
      config.headers = config.headers || {}
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  }
  if (authMode === 'fnos') {
    return config
  }

  const method = (config.method || 'get').toLowerCase()
  if (!['get', 'head', 'options'].includes(method)) {
    const csrf = readCookie('arsenal_csrf')
    if (csrf) {
      config.headers = config.headers || {}
      config.headers['X-CSRF-Token'] = csrf
    }
  }
  return config
})

function triggerUnauthorized() {
  if (!unauthorizedHandler || unauthorizedFired) return
  unauthorizedFired = true
  unauthorizedHandler()
}

function isFnOSLoginPage(response: AxiosResponse): boolean {
  if (authMode !== 'fnos') return false
  if (response.config?.responseType === 'blob') return false
  const contentType = String(response.headers?.['content-type'] ?? '').toLowerCase()
  return contentType.includes('text/html')
}

api.interceptors.response.use(
  (response) => {
    if (isFnOSLoginPage(response)) {
      triggerUnauthorized()
      return Promise.reject(new Error('FNOS_AUTH_REQUIRED'))
    }
    return response
  },
  (error: AxiosError) => {
    const status = error.response?.status
    const authFailed = status === 401 || (authMode === 'fnos' && status === 403)
    if (authFailed) {
      const url = String(error.config?.url || '')
      const isAuthEntry =
        url.includes('/auth/login') ||
        url.includes('/auth/app/login') ||
        url.includes('/auth/app/refresh') ||
        url.includes('/setup/admin')
      if (!isAuthEntry) {
        triggerUnauthorized()
      }
    }
    return Promise.reject(error)
  },
)

export interface ApiErrorBody {
  error?: {
    code?: string
    message?: string
    message_key?: string
  }
}

export function errorMessage(err: unknown): string {
  const axiosErr = err as AxiosError<ApiErrorBody>
  if (axiosErr?.response?.data?.error?.message) {
    return axiosErr.response.data.error.message
  }
  if (axiosErr?.message) {
    return axiosErr.message
  }
  return '操作失败'
}

export function errorCode(err: unknown): string {
  const axiosErr = err as AxiosError<ApiErrorBody>
  return axiosErr?.response?.data?.error?.code || ''
}

export function errorStatus(err: unknown): number {
  const axiosErr = err as AxiosError
  return axiosErr?.response?.status || 0
}

export function requestWithBase<T>(config: AxiosRequestConfig): Promise<T> {
  return api.request<T>(config).then((response) => response.data)
}

export default api
