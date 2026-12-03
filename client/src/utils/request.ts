import axios from 'axios'
import { toast } from './toast'
import { router } from '../router/router'
import { clearAuthToken, getToken, setToken } from './token'

/*
  对 axios 做简单的封装处理
  顶部进度条代替原来的全屏 loading, 避免页面闪动
*/

// ---------------------------------- 顶部进度条 ----------------------------------
let progressEl: HTMLDivElement | null = null
let pending = 0
let hideTimer: ReturnType<typeof setTimeout> | null = null

const ensureProgress = () => {
  if (progressEl) return progressEl
  progressEl = document.createElement('div')
  progressEl.className = 'global-progress'
  progressEl.style.width = '0'
  document.body.appendChild(progressEl)
  return progressEl
}

const startProgress = () => {
  pending++
  const el = ensureProgress()
  if (hideTimer) {
    clearTimeout(hideTimer)
    hideTimer = null
  }
  el.style.opacity = '1'
  el.style.width = '18%'
  setTimeout(() => {
    if (pending > 0) el.style.width = '62%'
  }, 120)
}

const finishProgress = () => {
  pending = Math.max(0, pending - 1)
  if (pending > 0) return
  const el = ensureProgress()
  el.style.width = '100%'
  hideTimer = setTimeout(() => {
    el.style.opacity = '0'
    setTimeout(() => {
      el.style.width = '0'
    }, 200)
  }, 180)
}

const http = (options: any) => {
  return new Promise((resolve, reject) => {
    const service = axios.create({
      baseURL: `/api`,
      timeout: 80000,
    })

    // 请求拦截
    service.interceptors.request.use((config: any) => {
      startProgress()
      const token = getToken()
      if (token && token.value.length > 0) {
        config.headers[token.key] = token.value
      }
      return config
    }, (error) => {
      finishProgress()
      return Promise.reject(error)
    })

    // 响应拦截
    service.interceptors.response.use((response) => {
      finishProgress()
      const token = response.headers['new-token']
      if (token && token.length > 0) {
        setToken(token)
      }
      return response.data
    }, (error) => {
      finishProgress()
      const status = error?.response?.status
      const current = router.currentRoute.value
      const inAdmin = current.path.startsWith('/admin')
      if (status === 401) {
        clearAuthToken()
        toast.error(error.response.data?.msg || '登录信息已失效, 请重新登录')
        router.replace({ path: inAdmin ? '/admin/login' : '/login', query: { redirect: current.fullPath } })
      } else if (status === 403) {
        toast.error(error.response.data?.msg || '无访问权限')
        if (inAdmin) router.replace({ path: '/admin/login', query: { redirect: current.fullPath } })
      } else if (status === 409) {
        toast.warning(error.response.data?.msg || '数据已变化，请刷新后重试')
      } else {
        toast.error('服务器繁忙，请稍后再试')
      }
      return Promise.reject(error)
    })

    service(options)
        .then((res) => resolve(res))
        .catch((err) => reject(err))
  })
}

const ApiGet = (url: string, params?: any) => http({ url, method: 'get', params })
const ApiPost = (url: string, data?: any) => http({ url, method: 'post', data })

export { http, ApiGet, ApiPost }
