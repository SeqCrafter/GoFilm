// 巨量官方解析入口；备用入口只替换播放器域名，不修改片源地址。
export const JULIANG_PLAYER_ORIGINS = [
  'https://jimaoys99.com',
  'https://jimaoys97.com',
  'https://jimaoys95.com',
] as const

export function juliangPlayerUrl(source: string, playFrom: string, entry = 0): string {
  let parsed: URL
  try { parsed = new URL(source) } catch { return '' }
  if (!['https:', 'http:'].includes(parsed.protocol)) return ''
  // jlplayer 是完整播放页，不能再当作视频地址套一层解析。
  if (playFrom === 'jlplayer') return source
  const origin = JULIANG_PLAYER_ORIGINS[entry] || JULIANG_PLAYER_ORIGINS[0]
  const query = new URLSearchParams({ url: source, autoplay: '1' })
  return `${origin}/parse?${query.toString()}`
}
