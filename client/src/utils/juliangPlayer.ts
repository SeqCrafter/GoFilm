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
    return `${template.replace(/\/+$/, '')}/parse?${parseQuery(source)}`
  }
  const origin = JULIANG_PLAYER_ORIGINS[entry] || JULIANG_PLAYER_ORIGINS[0]
  return `${origin}/parse?${parseQuery(source)}`
}

export function juliangPlayerUrl(source: string, playFrom: string, entry = 0): string {
  return buildPlayerUrl(source, playFrom, '', entry)
}
