import assert from 'node:assert/strict'
import test from 'node:test'
import { buildPlayerUrl, juliangPlayerUrl, JULIANG_PLAYER_ORIGINS } from './juliangPlayer.ts'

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
