import { ApiGet } from '@/utils/request'

/*
  站点配置: 前台多个页面(首页公告、播放器地址)都要读, 只请求一次并缓存;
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

let cached: Promise<SiteConfig> | null = null

export function loadSiteConfig(): Promise<SiteConfig> {
  if (!cached) {
    cached = ApiGet('/config/basic')
        .then((resp: any) => (resp?.code === 0 ? (resp.data || {}) : {}))
        .catch(() => ({}))
  }
  return cached
}

export function refreshSiteConfig() {
  cached = null
}
