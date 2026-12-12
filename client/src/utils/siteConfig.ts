import { ApiGet } from '@/utils/request'

/*
  站点配置: 前台多个页面(首页公告、播放器地址)都要读, 短时共享请求;
  后台保存后调用 refreshSiteConfig 让缓存失效
*/
export interface SiteConfig {
  siteName?: string
  domain?: string
  logo?: string
  notice?: string
  playerUrl?: string
  // 注册页人机校验的站点密钥, 为空表示未开启
  turnstileSiteKey?: string
  state?: boolean
  [key: string]: any
}

function sharedRequest<T>(fetchData: () => Promise<T>, fallback: () => T) {
  let pending: Promise<T> | undefined
  let expires = 0
  function load() {
    if (!pending || Date.now() >= expires) {
      expires = Date.now() + 60_000
      const request = fetchData().catch(() => {
        if (pending === request) pending = undefined
        return fallback()
      })
      pending = request
    }
    return pending
  }
  return { load, reset: () => { pending = undefined } }
}

const config = sharedRequest<SiteConfig>(async () => {
  const resp: any = await ApiGet('/config/basic')
  if (resp?.code !== 0 || !resp.data) throw new Error('站点配置加载失败')
  return resp.data
}, () => ({}))

export const loadSiteConfig = config.load
export const refreshSiteConfig = config.reset

export const loadNavCategories = sharedRequest<any[]>(async () => {
  const resp: any = await ApiGet('/navCategory')
  if (resp?.code !== 0 || !Array.isArray(resp.data)) throw new Error('导航加载失败')
  return resp.data
}, () => []).load
