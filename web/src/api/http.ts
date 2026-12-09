import axios from 'axios'
import { ElMessage } from 'element-plus'

export const TOKEN_KEY = 'qd_token'

export function basePath(): string {
  const entry = (window as any).__QD_PORTAL__ ? (window as any).__QD_ENTRY__ : ''
  if (entry) {
    return `/${entry}/`
  }
  const path = location.pathname
  return path.endsWith('/') ? path : path.replace(/\/[^/]*$/, '/')
}

export function apiURL(path = ''): string {
  return basePath() + 'api/' + path.replace(/^\//, '')
}

export const http = axios.create({
  baseURL: (() => {
    const entry = (window as any).__QD_PORTAL__ ? (window as any).__QD_ENTRY__ : ''
    return entry ? `/${entry}/api` : 'api'
  })(),
  timeout: 30000
})

http.interceptors.request.use((cfg) => {
  const token = localStorage.getItem(TOKEN_KEY)
  if (token) {
    cfg.headers.Authorization = `Bearer ${token}`
  }
  return cfg
})

http.interceptors.response.use(
  (res) => res.data?.data,
  (err) => {
    const status = err.response?.status
    const msg = err.response?.data?.msg || err.message || '请求失败'
    if (status === 401) {
      localStorage.removeItem(TOKEN_KEY)
      if (!location.hash.includes('/login')) {
        const portal = (window as any).__QD_PORTAL__
        location.hash = portal ? '#/portal/login' : '#/login'
      }
    }
    ElMessage.error(msg)
    return Promise.reject(new Error(msg))
  }
)
