import assert from 'node:assert/strict'
import test from 'node:test'
import { buildPlayerUrl, juliangPlayerUrl, JULIANG_PLAYER_ORIGINS, isJuliangShare, withoutEpisodeNavigation, juliangProgress, matchingProgress } from './juliangPlayer.ts'

test('智能地址及签名参数恰好编码一次', () => {
  const source = 'https://media.example/public/playback/token/smart.m3u8?sign=a%2Fb&key=x+y$z'
  const result = new URL(juliangPlayerUrl(source, 'jlm3u8'))
  assert.equal(result.origin, JULIANG_PLAYER_ORIGINS[0])
  assert.equal(result.pathname, '/parse')
  assert.equal(result.searchParams.get('url'), source)
  assert.equal(result.searchParams.get('autoplay'), '1')
  assert.equal(result.searchParams.size, 2)
})

test('jlplayer 完整页面不重复解析或替换片源域名', () => {
  const source = 'https://player.example/s/token?key=abc%2Bdef'
  assert.equal(juliangPlayerUrl(source, 'jlplayer', 2), source)
})

test('备用入口只改变解析入口，旧片源也使用巨量播放器', () => {
  const source = 'https://media.example/video.mp4?token=abc'
  const result = new URL(juliangPlayerUrl(source, '', 1))
  assert.equal(result.origin, JULIANG_PLAYER_ORIGINS[1])
  assert.equal(result.searchParams.get('url'), source)
  assert.equal(new URL(juliangPlayerUrl(source, '', 99)).origin, JULIANG_PLAYER_ORIGINS[0])
})

test('拒绝空地址、非法地址和非 HTTP 协议', () => {
  for (const source of ['', 'not-a-url', 'javascript:alert(1)', 'data:text/html,test']) {
    assert.equal(juliangPlayerUrl(source, 'jlplayer'), '')
    assert.equal(juliangPlayerUrl(source, 'jlm3u8'), '')
  }
})

test('后台配置的播放器地址支持 {url} 模板与只填域名', () => {
  const source = 'https://media.example/video.mp4?token=abc%2Bdef'
  assert.equal(buildPlayerUrl(source, 'jlm3u8', 'https://my.example/play?u={url}&autoplay=1'),
      `https://my.example/play?u=${encodeURIComponent(source)}&autoplay=1`)
  const byOrigin = new URL(buildPlayerUrl(source, 'jlm3u8', 'https://my.example/'))
  assert.equal(byOrigin.origin, 'https://my.example')
  assert.equal(byOrigin.pathname, '/parse')
  assert.equal(byOrigin.searchParams.get('url'), source)
  // 配置异常时回退到内置入口, 完整播放页仍然直出
  assert.equal(new URL(buildPlayerUrl(source, 'jlm3u8', 'javascript:alert(1)')).origin, JULIANG_PLAYER_ORIGINS[0])
  assert.equal(buildPlayerUrl(source, 'jlplayer', 'https://my.example/play?u={url}'), source)
})

test('保留带签名、未知域名和非标准格式的 jlplayer 原地址', () => {
  const path = '/s/' + 'a'.repeat(32)
  for (const source of [
    'https://jimaoys95.com' + path + '?sign=a%2Bb',
    'https://jimaoys95.com.example.org' + path,
    'https://jimaoys95.com/s/token',
    'https://jimaoys95.com/parse?url=abc',
  ]) assert.equal(buildPlayerUrl(source, 'jlplayer'), source)
})

test('只处理巨量完整播放页，不改变原 URL 或智能 m3u8 解析', () => {
  const url = 'https://jimaoys95.com/s/' + 'a'.repeat(32) + '?channel=abc'
  assert.equal(buildPlayerUrl(url, 'jlplayer'), url)
  assert.equal(isJuliangShare(url, 'jlplayer'), true)
  assert.equal(isJuliangShare(url, 'jlm3u8'), false)
  assert.equal(isJuliangShare(url.replace('.com', '.com.example.org'), 'jlplayer'), false)
  assert.equal(isJuliangShare(url.replace('/s/', '/parse/'), 'jlplayer'), false)
})

test('仅保留当前集，保留弹幕匹配所需季集信息和全部线路', () => {
  const shareKey = 'a'.repeat(32)
  const page = 'https://jimaoys95.com/s/' + shareKey
  const boot = {
    shareKey, unit: 'ep2', title: '</script>',
    navigation: [{ unitId: 'ep1' }, { unitId: 'ep2', unitKind: 'EPISODE', seasonNumber: 2, episodeNumber: 7, summary: '本集简介' }, { unitId: 'ep3' }],
    sources: Array.from({ length: 8 }, (_, i) => ({ id: i, url: 'https://media.example/' + i + '?key=x%2By' })),
    danmaku: { apiBase: '/danmaku', year: 2026 }
  }
  const result = withoutEpisodeNavigation(JSON.stringify(boot), page)
  assert.deepEqual(JSON.parse(result), { ...boot, navigation: [boot.navigation[1]] })
  const unmatched = withoutEpisodeNavigation(JSON.stringify({ ...boot, unit: 'unknown' }), page)
  assert.deepEqual(JSON.parse(unmatched).navigation, [])
  assert.ok(!result.includes('</script>'))
  assert.throws(() => withoutEpisodeNavigation(JSON.stringify(boot), page.replace(shareKey, 'b'.repeat(32))))
  assert.throws(() => withoutEpisodeNavigation('{}', page))
})

test('续播只接受当前沙箱的有效时间，切集前保存最后进度，账号与访客隔离', t => {
  const original = Object.getOwnPropertyDescriptor(globalThis, 'localStorage')
  const items = new Map()
  Object.defineProperty(globalThis, 'localStorage', { configurable: true, value: {
    getItem: key => items.get(key) ?? null,
    setItem: (key, value) => items.set(key, value)
  } })
  t.after(() => {
    if (original) Object.defineProperty(globalThis, 'localStorage', original)
    else delete globalThis.localStorage
  })
  const source = 'https://jimaoys95.com/s/' + 'a'.repeat(32)
  const frame = {}
  const progress = juliangProgress(source, 1)
  const message = seconds => ({ source: frame, origin: 'null', data: { type: 'gofilm:jl-progress', seconds } })
  const update = message(120)
  update.data.duration = 2080
  assert.deepEqual(progress.receive(update, frame), { progress: 120, duration: 2080 })
  progress.receive(message(121.5), frame)
  progress.receive(message(300), {})
  progress.receive({ ...message(300), origin: 'https://example.org' }, frame)
  for (const invalid of [-1, Infinity, NaN, '300', null]) progress.receive(message(invalid), frame)
  progress.flush()
  assert.equal(juliangProgress(source, 1).initial, 121.5)
  assert.equal(juliangProgress(source, 2).initial, 0)
  assert.equal(juliangProgress(source).initial, 0)
  assert.equal(juliangProgress('https://jimaoys95.com/s/' + 'b'.repeat(32), 1).initial, 0)
  progress.receive(message(0), frame)
  progress.flush()
  assert.equal(juliangProgress(source, 1).initial, 0)
})

test('历史入口支持第 0 集，仅恢复相同影片、线路和集数的秒级进度', () => {
  const mid = '643949837544522068'
  const sourceId = '8A6D2FDE0C7241EB'
  const time = { progress: 143.5, duration: 2079.52 }
  const entry = { mid, sourceId, episodeIndex: 0, ...time }
  assert.deepEqual(matchingProgress(entry, mid, sourceId, 0), time)
  assert.equal(matchingProgress(entry, '643949837544522069', sourceId, 0), null)
  assert.equal(matchingProgress(entry, mid, 'other', 0), null)
  assert.equal(matchingProgress(entry, mid, sourceId, 1), null)
  assert.equal(matchingProgress(null, mid, sourceId, 0), null)
  assert.equal(matchingProgress({ ...entry, progress: -1 }, mid, sourceId, 0), null)
})

test('仅 jlplayer 直出，其他来源即使使用分享页地址也走配置的解析入口', () => {
  const source = 'https://jimaoys95.com/s/' + 'a'.repeat(32) + '?sign=a%2Bb&key=x+y'
  const prefix = 'https://custom.example/parse?url='
  assert.equal(buildPlayerUrl(source, 'jlplayer', prefix), source)
  for (const from of ['jlm3u8', 'm3u8', 'mp4', 'other', '']) {
    const result = new URL(buildPlayerUrl(source, from))
    assert.equal(result.origin + result.pathname, 'https://jimaoys99.com/parse')
    assert.equal(result.searchParams.get('url'), source)
    assert.equal(isJuliangShare(source, from), false)
    assert.equal(buildPlayerUrl(source, from, prefix), prefix + encodeURIComponent(source))
  }
})

test('完整页将 OCR 模块根路径解析到播放站，保持其他 API 配置不变', () => {
  const shareKey = 'a'.repeat(32)
  const page = 'https://jimaoys95.com/s/' + shareKey
  const boot = { shareKey, navigation: [], sources: [{}], assetBase: '/jl-shield-runtime', apiBase: '/jl-shield-runtime' }
  const result = JSON.parse(withoutEpisodeNavigation(JSON.stringify(boot), page))
  assert.deepEqual(result, { ...boot, assetBase: 'https://jimaoys95.com/jl-shield-runtime' })
  boot.assetBase = 'https://cdn.example/runtime'
  assert.deepEqual(JSON.parse(withoutEpisodeNavigation(JSON.stringify(boot), page)), boot)
})
