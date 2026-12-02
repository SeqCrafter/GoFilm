<template>
  <div class="play">
    <div class="shell play__inner">
      <div class="play__stage"><div id="player-full" ref="playerContainer" class="play__player-container"/><div v-if="!currentUrl && loaded" class="play__placeholder"><p>暂无可用播放地址</p></div></div>
      <div class="play__bar">
        <div class="play__info"><RouterLink class="play__title" :to="{ path: '/vod/detail', query: { id: String(detail.mid) } }">{{ detail.name }}<span v-if="current.episode" class="play__episode">{{ current.episode }}</span></RouterLink><div class="play__meta"><span v-if="detail.cName">{{ detail.cName }}</span><span v-if="detail.year">{{ detail.year }}</span><span v-if="detail.area">{{ detail.area }}</span><span v-if="detail.remarks">{{ detail.remarks }}</span></div></div>
        <div class="play__controls"><button class="chip" type="button" :class="{ 'is-active': autoplay }" @click="toggleAutoplay">{{ autoplay ? '自动连播' : '手动播放' }}</button><button class="chip" type="button" :disabled="!hasNext" @click="nextEpisode">下一集</button><button class="chip" type="button" :class="{ 'is-active': favorite }" @click="toggleFavorite">{{ favorite ? '已收藏' : '收藏' }}</button><ShareButton v-if="detail.mid" :url="shareLink" :title="detail.name"/></div>
      </div>
      <section class="play__episodes section"><div class="play__episodes-head"><div><span class="eyebrow">Episodes</span><h2 class="display-md play__episodes-title">播放列表</h2></div><input v-model="episodeQuery" class="play__search" type="search" placeholder="搜索集数"/></div><div v-if="sources.length > 1" class="play__tabs"><button v-for="s in sources" :key="s.id" type="button" class="chip" :class="{ 'is-active': String(s.id) === String(activeSource) }" @click="changeSource(s.id)">{{ s.name }}</button></div><div v-if="filteredEpisodes.length" class="play__grid"><button v-for="(e, i) in filteredEpisodes" :key="i" type="button" class="play__item" :class="{ 'is-active': episodeIndex(i) === currentIndex }" @click="playEpisode(episodeIndex(i))">{{ e.episode }}</button></div><EmptyState v-else text="暂无选集信息"/></section>
      <section v-if="detail.content" class="play__story panel"><h3 class="play__story-title">剧情简介</h3><p class="play__story-text" v-html="detail.content"/></section>
      <FilmComments v-if="detail.mid" :mid="detail.mid" :episode="currentIndex < 0 ? 0 : currentIndex"/>
      <section v-if="relate.length" class="section"><SectionHeader title="猜你喜欢" eyebrow="More Like This" :to="`/vod/type/${detail.pid || 1}`"/><PosterRail :list="relate"/></section>
    </div>
  </div>
</template>
<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ApiGet } from '@/utils/request'
import { authState, getToken } from '@/utils/token'
import type { HistoryEntry } from '@/utils/userMedia'
import { cookieUtil, COOKIE_KEY_MAP } from '@/utils/cookie'
import { mediaApi, playUrl } from '@/utils/userMedia'
import { toast } from '@/utils/toast'
import SectionHeader from '@/components/media/SectionHeader.vue'
import PosterRail from '@/components/media/PosterRail.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import FilmComments from '@/components/media/FilmComments.vue'
import ShareButton from '@/components/media/ShareButton.vue'
import Player, { Events } from 'xgplayer'
import 'xgplayer/dist/index.min.css'
import HlsPlugin from 'xgplayer-hls'
const route = useRoute(); const router = useRouter()
const loaded = ref(false); const autoplay = ref(true); const episodeQuery = ref(''); const activeSource = ref<string | number>(''); const current = ref<Record<string, any>>({}); const currentUrl = ref(''); const detail = ref<Record<string, any>>({}); const relate = ref<any[]>([]); const favorite = ref(false)
const playerContainer = ref<HTMLElement | null>(null); let player: Player | null = null; let loadSeq = 0; let saveTimer: ReturnType<typeof setInterval> | null = null; let currentGeneration = 0
const sources = computed<any[]>(() => Array.isArray(detail.value.list) ? detail.value.list : [])
const currentEpisodes = computed<any[]>(() => { const s = sources.value.find((x) => String(x.id) === String(activeSource.value)) || sources.value[0]; return Array.isArray(s?.linkList) ? s.linkList : [] })
const filteredEpisodes = computed(() => { const kw = episodeQuery.value.trim(); return kw ? currentEpisodes.value.filter((e) => String(e.episode ?? '').includes(kw)) : currentEpisodes.value })
const episodeIndex = (i: number) => currentEpisodes.value.indexOf(filteredEpisodes.value[i])
const currentIndex = computed(() => currentEpisodes.value.findIndex((e) => e.link === currentUrl.value))
const hasNext = computed(() => currentIndex.value >= 0 && currentIndex.value < currentEpisodes.value.length - 1)
const shareLink = computed(() => playUrl(detail.value.mid, activeSource.value, currentIndex.value < 0 ? 0 : currentIndex.value))
const isLoggedIn = () => Boolean(getToken()?.value)
// 播放器的记录归属独立于页面选集状态，避免切源、切片时把旧进度写到新一集。
let playingEntry: HistoryEntry | null = null
let playingUser: number | undefined
let pendingResume = 0
let historyWrites: Promise<unknown> = Promise.resolve()
let disposed = false
const stopPlayer = () => {
  currentGeneration++
  playingEntry = null
  if (saveTimer) { clearInterval(saveTimer); saveTimer = null }
  if (player) { const old = player; player = null; old.destroy() }
}
const finiteSeconds = (value: unknown) => Number.isFinite(Number(value)) ? Math.max(0, Number(value)) : 0
const playerPosition = () => {
  const duration = finiteSeconds(player?.duration)
  const progress = pendingResume || finiteSeconds(player?.currentTime)
  return { progress: duration > 0 ? Math.min(progress, duration) : progress, duration }
}
const saveServerHistory = () => {
  if (!isLoggedIn() || !playingEntry || playingUser !== authState.user?.id) return historyWrites
  const entry = { ...playingEntry, ...playerPosition() }
  const owner = playingUser
  // 串行保存同一播放器的快照，防止旧集的慢请求覆盖新集记录。
  historyWrites = historyWrites.catch(() => undefined).then(async () => {
    if (!isLoggedIn() || owner !== authState.user?.id) return
    try { await mediaApi.saveHistory(entry) } catch { /* 记录保存失败不打断播放 */ }
  })
  return historyWrites
}
const saveCookieHistory = () => {
  if (isLoggedIn() || !detail.value.mid) return
  try { const raw = cookieUtil.getCookie(COOKIE_KEY_MAP.FILM_HISTORY); const history = raw ? JSON.parse(raw) : {}; history[String(detail.value.mid)] = { name: detail.value.name, picture: detail.value.picture, link: shareLink.value, episode: current.value.episode || '播放', timeStamp: Date.now() }; cookieUtil.setCookie(COOKIE_KEY_MAP.FILM_HISTORY, JSON.stringify(history)) } catch { /* malformed legacy cookie is ignored */ }
}
const saveHistory = () => { if (isLoggedIn()) void saveServerHistory(); else saveCookieHistory() }
const setupPlayer = async (url: string, resume = 0) => {
  stopPlayer()
  const generation = currentGeneration
  const entry: HistoryEntry = { mid: detail.value.mid, sourceId: String(activeSource.value), episodeIndex: currentIndex.value, episode: String(current.value.episode || ''), progress: 0, duration: 0 }
  await nextTick()
  const container = playerContainer.value
  if (disposed || generation !== currentGeneration || !container || !url) return
  pendingResume = finiteSeconds(resume)
  playingEntry = entry
  playingUser = authState.user?.id
  player = new Player({ el: container, url, autoplay: autoplay.value, fluid: true, lang: 'zh', playbackRate: [0.75, 1, 1.25, 1.5, 2], plugins: /\.m3u8(?:[?#]|$)/i.test(url) ? [HlsPlugin] : [], customStyle: { progressColor: getComputedStyle(document.documentElement).getPropertyValue('--accent').trim() || '#9C7018' } })
  const seek = () => {
    if (generation !== currentGeneration || !player || pendingResume <= 0) return
    try { player.currentTime = player.duration > 0 ? Math.min(pendingResume, Math.max(0, player.duration - 1)) : pendingResume; pendingResume = 0 } catch { /* 等待媒体就绪后重试 */ }
  }
  player.on(Events.LOADED_METADATA, seek)
  player.on(Events.CANPLAY, seek)
  player.on(Events.ENDED, () => { saveHistory(); if (autoplay.value && hasNext.value) void applyEpisode(currentIndex.value + 1) })
  player.on(Events.PAUSE, saveHistory)
  saveTimer = setInterval(saveHistory, 15000)
}
const applyEpisode = async (index: number, replace = true, resume = 0) => {
  const ep = currentEpisodes.value[index]; if (!ep) return
  if (player) saveHistory()
  current.value = ep; currentUrl.value = ep.link
  const seq = ++loadSeq
  await setupPlayer(ep.link, resume)
  if (seq !== loadSeq) return
  saveHistory()
  if (replace) await router.replace({ path: '/vod/play', query: { id: String(detail.value.mid), sid: String(activeSource.value), ep: String(index) } })
}
const playEpisode = (index: number) => { if (index >= 0) void applyEpisode(index) }
const changeSource = (id: string | number) => { activeSource.value = id; void applyEpisode(0) }
const nextEpisode = () => { if (hasNext.value) void applyEpisode(currentIndex.value + 1) }
const toggleAutoplay = () => { autoplay.value = !autoplay.value }
const toggleFavorite = async () => { if (!isLoggedIn()) { toast.info('登录后即可收藏'); return } try { const result = await mediaApi.favorite(detail.value.mid, !favorite.value); favorite.value = result.favorite; toast.success(favorite.value ? '已加入收藏' : '已取消收藏') } catch { /* API layer reports failure */ } }
const load = async () => {
  const seq = ++loadSeq
  await saveServerHistory()
  if (disposed || seq !== loadSeq) return
  stopPlayer()
  const id = String(route.query.id ?? ''); loaded.value = false; favorite.value = false
  if (!id) { detail.value = {}; currentUrl.value = ''; loaded.value = true; return }
  const requestedSource = String(route.query.sid ?? ''); const requestedEp = route.query.ep == null ? null : Math.max(0, Number(route.query.ep) || 0)
  try {
    const resp: any = await ApiGet('/filmPlayInfo', { id, playFrom: requestedSource, episode: requestedEp ?? 0 }); if (seq !== loadSeq) return
    if (resp?.code !== 0) { loaded.value = true; return }
    const data = resp.data || {}; detail.value = data.detail || {}; relate.value = data.relate || []
    activeSource.value = requestedSource || data.currentPlayFrom || sources.value[0]?.id || ''; current.value = data.current || {}; currentUrl.value = current.value?.link || ''
    let history: any = null
    if (isLoggedIn() && detail.value.mid) { try { history = await mediaApi.findHistory(detail.value.mid) } catch { history = null } }
    if (seq !== loadSeq) return
    let source = activeSource.value; let epIndex = requestedEp ?? Number(data.currentEpisode ?? 0)
    if (requestedEp == null && history?.sourceId) { source = history.sourceId; activeSource.value = source; epIndex = Number(history.episodeIndex || 0) }
    if (!sources.value.some(s => String(s.id) === String(activeSource.value))) activeSource.value = sources.value[0]?.id || ''
    if (!currentEpisodes.value[epIndex]) epIndex = 0
    const resumeRequested = route.query.resume === '1' || requestedEp == null
    const resumeProgress = resumeRequested && history && String(history.sourceId) === String(activeSource.value) && Number(history.episodeIndex) === epIndex
      ? Number(history.progress || 0) : 0
    loaded.value = true
    if (currentEpisodes.value[epIndex]) await applyEpisode(epIndex, false, resumeProgress)
    else if (currentUrl.value) { await setupPlayer(currentUrl.value, resumeProgress); saveHistory() }
    if (isLoggedIn() && detail.value.mid) { try { favorite.value = (await mediaApi.checkFavorite(detail.value.mid)).favorite } catch { favorite.value = false } }
  } catch { loaded.value = true }
}
onMounted(load)
watch(() => [route.query.id, route.query.sid, route.query.ep], (value, old) => {
  if (old && value.every((part, index) => part === old[index])) return
  if (String(route.query.id) === String(detail.value.mid) && String(route.query.sid) === String(activeSource.value) && Number(route.query.ep) === currentIndex.value && player) return
  saveHistory()
  void load()
})
watch(() => authState.user?.id, () => { if (loaded.value && detail.value.mid) void load() })
const flushHistory = () => { if (document.visibilityState === 'hidden') saveHistory() }
onMounted(() => document.addEventListener('visibilitychange', flushHistory))
onBeforeUnmount(() => { disposed = true; loadSeq++; saveHistory(); stopPlayer(); document.removeEventListener('visibilitychange', flushHistory) })
</script>
<style scoped>
.play { padding-top:1.5rem; }.play__stage { position:relative; width:100%; aspect-ratio:16/9; overflow:hidden; border-radius:var(--r-lg); background:#0B0908; border:1px solid var(--line); box-shadow:var(--shadow-lg); }.play__player,.play__player-container { width:100%; height:100%; }.play__placeholder { position:absolute; inset:0; display:flex; align-items:center; justify-content:center; color:rgb(255 255 255 / .5); }.play__bar { display:flex; align-items:flex-start; justify-content:space-between; gap:1.5rem; padding:1.1rem 0 0; flex-wrap:wrap; }.play__info { min-width:0; }.play__title { display:inline-flex; align-items:baseline; gap:.5rem; font:600 20px var(--font-display); color:var(--fg); }.play__episode { font:13px var(--font-sans); color:var(--accent); }.play__meta { display:flex; flex-wrap:wrap; gap:.75rem; margin-top:.35rem; font-size:13px; color:var(--fg-subtle); }.play__controls { display:flex; align-items:center; gap:.5rem; flex-wrap:wrap; }.play__episodes-head { display:flex; align-items:flex-end; justify-content:space-between; gap:1rem; margin-bottom:1.25rem; flex-wrap:wrap; }.play__episodes-title { margin-top:.55rem; }.play__search { height:38px; width:200px; padding:0 1rem; font-size:13.5px; color:var(--fg); border-radius:var(--r-full); border:1px solid var(--line); background:var(--bg-elevated); outline:none; }.play__tabs { display:flex; flex-wrap:wrap; gap:.35rem; margin-bottom:1rem; }.play__grid { display:grid; grid-template-columns:repeat(auto-fill,minmax(104px,1fr)); gap:.55rem; }.play__item { height:44px; padding:0 .6rem; font-size:13px; color:var(--fg-muted); border-radius:var(--r-sm); border:1px solid var(--line); background:var(--bg-elevated); overflow:hidden; white-space:nowrap; text-overflow:ellipsis; }.play__item:hover { color:var(--accent); border-color:rgb(var(--glow-rgb) / .6); }.play__item.is-active { color:var(--accent-ink); background:var(--accent); border-color:var(--accent); }.play__story { margin-top:2rem; padding:1.5rem; }.play__story-title { margin-bottom:.75rem; font:600 18px var(--font-display); }.play__story-text { font-size:15px; line-height:1.75; color:var(--fg-muted); }
@media (max-width:720px) { .play__search { width:100%; } }
</style>
