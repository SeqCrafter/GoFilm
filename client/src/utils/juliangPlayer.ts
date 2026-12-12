// 巨量官方解析入口；后台未配置播放器地址时使用，备用入口只替换播放器域名，不修改片源地址。
export const JULIANG_PLAYER_ORIGINS = [
  'https://jimaoys99.com',
  'https://jimaoys97.com',
  'https://jimaoys95.com',
] as const

// 自定义播放器地址中的片源占位符
export const PLAYER_URL_PLACEHOLDER = '{url}'

const parseQuery = (source: string) => new URLSearchParams({ url: source, autoplay: '1' }).toString()

/*
  按站点配置生成 iframe 播放页地址:
  1. 配置含 {url} 占位时按模板替换;
  2. 只填域名时按 <域名>/parse?url=... 拼装;
  3. 未配置时使用内置的巨量解析入口。
*/
export function buildPlayerUrl(source: string, playFrom: string, playerUrl = '', entry = 0): string {
  let parsed: URL
  try { parsed = new URL(source) } catch { return '' }
  if (!['https:', 'http:'].includes(parsed.protocol)) return ''
  // jlplayer 是完整播放页，不能再当作视频地址套一层解析。
  if (playFrom === 'jlplayer') return source
  const template = playerUrl.trim()
  // 只接受 http(s) 地址, 后台配置异常时回退到内置入口, 避免 iframe 加载非预期协议
  if (/^https?:\/\//i.test(template)) {
    if (template.includes(PLAYER_URL_PLACEHOLDER)) {
      return template.split(PLAYER_URL_PLACEHOLDER).join(encodeURIComponent(source))
    }
    if (/[?&]url=$/.test(template)) return template + encodeURIComponent(source)
    return `${template.replace(/\/+$/, '')}/parse?${parseQuery(source)}`
  }
  const origin = JULIANG_PLAYER_ORIGINS[entry] || JULIANG_PLAYER_ORIGINS[0]
  return `${origin}/parse?${parseQuery(source)}`
}

export function juliangPlayerUrl(source: string, playFrom: string, entry = 0): string {
  return buildPlayerUrl(source, playFrom, '', entry)
}

// 仅处理巨量的完整分享页，普通 m3u8 解析和其他站点保持原有流程。
export function isJuliangShare(source: string, playFrom: string): boolean {
  if (playFrom !== 'jlplayer') return false
  try {
    const page = new URL(source)
    return /^https:\/\/jimaoys\d+\.com$/.test(page.origin) && !page.username && !page.password
        && /^\/s\/[a-f0-9]{32}\/?$/.test(page.pathname)
  } catch {
    return false
  }
}

// 弹幕匹配和封面简介需要当前集的季、集等信息。仅保留当前集，播放器就无其他集可切换或连播。
// 保留 shareKey，避免播放器再次匹配整部剧；sources 中的所有线路原样保留。
export function withoutEpisodeNavigation(json: string, source: string): string {
  const boot = JSON.parse(json)
  if (!boot?.shareKey || boot.shareKey !== new URL(source).pathname.split('/')[2]
      || !Array.isArray(boot.navigation) || !Array.isArray(boot.sources) || !boot.sources.length) {
    throw new Error('播放器配置与当前剧集不匹配')
  }
  const current = boot.unit && boot.navigation.find((item: { unitId?: string } | null) => item?.unitId === boot.unit)
  boot.navigation = current ? [current] : []
  // ONNX Runtime 动态导入 WASM 模块时不会沿用 srcdoc 的 <base>。
  if (typeof boot.assetBase === 'string' && /^\/(?!\/)/.test(boot.assetBase)) {
    boot.assetBase = new URL(boot.assetBase, source).href
  }
  return JSON.stringify(boot).replace(/</g, '\\u003c')
}

const progressMessage = 'gofilm:jl-progress'
const validSeconds = (value: unknown): value is number =>
  typeof value === 'number' && Number.isFinite(value) && value >= 0 && value < 10_000_000

// 从观看记录进入时，只有同一影片、线路和集数可以复用服务端进度。
export function matchingProgress(history: { mid: string | number; sourceId: string; episodeIndex: number; progress: number; duration: number } | null,
                                 mid: string, sourceId: string, episode: number) {
  if (!history || String(history.mid) !== mid || history.sourceId !== sourceId || history.episodeIndex !== episode ||
      !validSeconds(history.progress) || !validSeconds(history.duration)) return null
  return { progress: history.progress, duration: history.duration }
}

// 每个账号保留最近 100 集。只接收当前沙箱的秒数，不允许播放器指定本站存储键。
export function juliangProgress(source: string, userId?: number) {
  const key = 'gofilm.jl.progress.' + (userId ?? 'guest')
  const episode = new URL(source).pathname.split('/')[2]
  function read(): Record<string, number> {
    try {
      const values = JSON.parse(localStorage.getItem(key) || '{}')
      return Object.fromEntries(Object.entries(values).filter(([id, time]) =>
        /^[a-f0-9]{32}$/.test(id) && validSeconds(time))) as Record<string, number>
    } catch { return {} }
  }

  const initial = read()[episode] ?? 0
  let pending: number | undefined
  let lastWrite = 0
  function flush() {
    if (pending === undefined) return
    lastWrite = Date.now()
    const values = read()
    delete values[episode]
    if (pending > 0) values[episode] = pending
    pending = undefined
    try {
      localStorage.setItem(key, JSON.stringify(Object.fromEntries(Object.entries(values).slice(-100))))
    } catch { /* 隐私模式或存储空间不足时仍可播放 */ }
  }
  function receive(event: MessageEvent, frame: Window | null | undefined) {
    if (!frame || event.source !== frame || event.origin !== 'null' ||
        event.data?.type !== progressMessage || !validSeconds(event.data.seconds)) return
    const seconds = event.data.seconds
    pending = seconds
    if (Date.now() - lastWrite >= 2000) flush()
    const duration = event.data.duration
    return { progress: seconds, duration: validSeconds(duration) && duration >= seconds ? duration : 0 }
  }
  return { initial, receive, flush }
}

export async function loadJuliangShare(source: string, signal: AbortSignal, seconds = 0): Promise<string> {
  if (!isJuliangShare(source, 'jlplayer')) throw new Error('无效播放页')
  const response = await fetch(source, { signal, credentials: 'omit', redirect: 'error', referrerPolicy: 'no-referrer' })
  if (!response.ok) throw new Error('播放页加载失败')
  const doc = new DOMParser().parseFromString(await response.text(), 'text/html')
  const boot = doc.querySelector('script#share-boot[type="application/json"]')
  if (!boot?.textContent) throw new Error('未找到播放器配置')
  boot.textContent = withoutEpisodeNavigation(boot.textContent, source)
  // srcdoc 的相对路径默认指向本站，必须将脚本、样式和接口指回原播放站。
  const base = doc.createElement('base')
  base.href = source
  const { resumeKey } = JSON.parse(boot.textContent)
  // srcdoc 为隔离源。只对当前分享站的已知接口做适配，不改变媒体、CDN 或其他站点的请求。
  const api = doc.createElement('script')
  const site = /^jimaoys(95|97|99)\.com$/.exec(new URL(source).hostname)?.[1]
  const apiBase = site ? new URL('/api/jlplayer/' + site + '/', window.location.origin).href : ''
  api.textContent = `
    (() => {
      // 隔离页的 blob 模块 Worker 可能异步启动失败，弹幕会一直隐藏等待排版结果。
      // 只让弹幕排版 Worker 使用插件自带的 data URL 回退，保留原排版算法和其他 Worker。
      const layoutWorkers = new WeakSet()
      const createURL = URL.createObjectURL
      window.Blob = new Proxy(Blob, {
        construct(target, args, ctor) {
          const blob = Reflect.construct(target, args, ctor)
          const parts = args[0]
          if (blob.type.startsWith('text/javascript') && Array.isArray(parts)
              && parts.some(part => typeof part === 'string' && part.includes('function getDanmuTop('))) {
            layoutWorkers.add(blob)
          }
          return blob
        }
      })
      URL.createObjectURL = function (object) {
        if (layoutWorkers.has(object)) throw new DOMException('Use danmaku worker fallback', 'NotSupportedError')
        return createURL.call(URL, object)
      }
      const original = window.fetch.bind(window)
      const apiBase = ${JSON.stringify(apiBase)}
      const routes = new Map([
        ['/public/playback/quality-grant', 'quality'],
        ['/public/playback/quality-windows', 'windows'],
        ['/open-api/v1/operations/crowd/session', 'crowd'],
        ['/open-api/v1/operations/crowd/report', 'report'],
        ['/open-api/v1/analytics/sessions', 'sessions'],
        ['/open-api/v1/analytics/events', 'events']
      ])
      function endpoint(input, method) {
        if (!apiBase || typeof input !== 'string') return
        const url = new URL(input, document.baseURI)
        if (url.origin !== new URL(document.baseURI).origin || url.search) return
        if (method === 'POST') return routes.get(url.pathname)
        const prefix = '/public/preview/contents/'
        if (method === 'GET' && url.pathname.startsWith(prefix)) {
          const id = url.pathname.slice(prefix.length)
          if (/^[0-9]{1,20}$/.test(id)) return 'preview/' + id
        }
      }
      window.fetch = (input, init) => {
        const action = endpoint(input, init?.method || 'GET')
        if (action) {
          return original(apiBase + action, {
            method: init?.method, body: init?.body, signal: init?.signal, keepalive: init?.keepalive,
            // 质量上报的 JSON Blob 会触发 Vite 拦截的跨域预检。正文保持不变，Go 校验后以 JSON 转发。
            headers: action === 'windows' ? { 'Content-Type': 'text/plain;charset=UTF-8' } : undefined,
            credentials: 'omit', referrerPolicy: 'no-referrer', redirect: 'error'
          })
        }
        // 弹幕接口允许跨域简单请求，正文仍是原始 JSON。
        if (input === '/danmaku/api/v2/match' && init?.method === 'POST' && typeof init.body === 'string') {
          const headers = new Headers(init.headers)
          if (headers.get('content-type') === 'application/json') {
            headers.set('content-type', 'text/plain;charset=UTF-8')
            return original(input, { ...init, headers })
          }
        }
        return original(input, init)
      }
      if (navigator.sendBeacon) {
        const beacon = navigator.sendBeacon.bind(navigator)
        navigator.sendBeacon = (url, body) => {
          if (endpoint(url, 'POST') !== 'windows') return beacon(url, body)
          window.fetch(url, { method: 'POST', body, keepalive: true }).catch(() => {})
          return true
        }
      }
    })()
  `
  doc.head.prepend(api)
  // 仅还原 Artplayer 的当前集时间。第三方设置和 sessionStorage 仍局限于沙箱。
  const resumeId = typeof resumeKey === 'string' ? resumeKey : ''
  const storage = doc.createElement('script')
  storage.textContent = `
    const resumeId = ${JSON.stringify(resumeId).replace(/</g, '\\u003c')}
    const initial = ${validSeconds(seconds) ? seconds : 0}
    for (const name of ['localStorage', 'sessionStorage']) {
      const data = new Map()
      const track = name === 'localStorage' && resumeId
      if (track && initial) data.set('emp.player', JSON.stringify({ times: { [resumeId]: initial } }))
      function notify(value) {
        if (!track) return
        try {
          const time = JSON.parse(value)?.times?.[resumeId] ?? 0
          const video = Array.from(document.querySelectorAll('video')).find(v => v.duration > 0 && !v.paused)
          if (Number.isFinite(time)) parent.postMessage({ type: '${progressMessage}', seconds: time, duration: video?.duration }, '*')
        } catch {}
      }
      Object.defineProperty(window, name, { value: {
        get length() { return data.size },
        key: index => Array.from(data.keys())[index] ?? null,
        getItem: key => data.get(String(key)) ?? null,
        setItem: (key, value) => {
          data.set(String(key), String(value))
          if (key === 'emp.player') notify(value)
        },
        removeItem: key => {
          if (data.delete(String(key)) && key === 'emp.player') notify(null)
        },
        clear: () => {
          if (data.has('emp.player')) notify(null)
          data.clear()
        }
      } })
    }
  `
  if (seconds >= 5 && resumeId) {
    // 分享页的封面会遮挡 Artplayer 计时关闭的续播层。复用原生跳转事件和时间换算，
    // 将提示留在封面上方，直到用户选择跳转、关闭或自行开始播放。
    const style = doc.createElement('style')
    style.textContent = `
      .art-auto-playback { display: none !important }
      #gofilm-resume { position: absolute; z-index: 100; bottom: 12%; left: 4%; display: flex;
        align-items: center; gap: 12px; background: #181818ed; color: white; padding: 10px 14px;
        border-radius: 8px; font: 14px system-ui }
      #gofilm-resume button { color: #edcb86; background: none; border: none; padding: 4px; font: inherit; cursor: pointer }
    `
    doc.head.append(style)
    const prompt = doc.createElement('script')
    prompt.textContent = `
      const observer = new MutationObserver(() => {
        const last = document.querySelector('.art-auto-playback-last')
        const jump = document.querySelector('.art-auto-playback-jump')
        if (!last?.textContent || !jump?.textContent) return
        observer.disconnect()
        const bar = document.createElement('div')
        bar.id = 'gofilm-resume'
        const action = document.createElement('button')
        action.textContent = jump.textContent
        action.onclick = () => { jump.click(); bar.remove() }
        const close = document.createElement('button')
        close.textContent = '×'
        close.setAttribute('aria-label', '关闭续播提示')
        close.onclick = () => bar.remove()
        bar.append(last.textContent, action, close)
        document.body.append(bar)
        document.addEventListener('playing', () => bar.remove(), { capture: true, once: true })
      })
      observer.observe(document.body, { subtree: true, childList: true, characterData: true })
    `
    doc.body.append(prompt)
  }
  doc.head.prepend(base, storage)
  return '<!doctype html>' + doc.documentElement.outerHTML
}
