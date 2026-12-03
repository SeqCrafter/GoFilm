import assert from 'node:assert/strict'
import test from 'node:test'
import { juliangPlayerUrl, JULIANG_PLAYER_ORIGINS } from './juliangPlayer.ts'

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
