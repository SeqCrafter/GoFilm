<template>
  <div class="play" :class="{ 'is-theater': theater }">
    <div class="play__cinema" data-mode="dark">
      <div class="shell">
        <nav class="play__breadcrumb" aria-label="当前位置"><RouterLink to="/">首页</RouterLink><span>/</span><RouterLink :to="`/vod/type/${detail.pid || 1}`">{{ detail.cName || '片库' }}</RouterLink><span>/</span><RouterLink :to="detailLocation">{{ detail.name || '加载中' }}</RouterLink><span>/</span><span>{{ current.episode }}</span></nav>
        <div class="play__layout">
          <div class="play__main">
            <div class="play__stage">
              <JuliangShare v-if="isJuliangShare(iframeSrc, currentPlayFrom)" :source="iframeSrc" :resume-seconds="resumeSeconds" @progress="updateProgress"/>
              <iframe v-else-if="iframeSrc && (currentPlayFrom === 'jlplayer' || playerUrl !== undefined)" :key="iframeSrc" :src="iframeSrc" class="play__player-container" title="巨量播放器" allow="autoplay; fullscreen; picture-in-picture" allowfullscreen/>
              <div v-else class="play__placeholder"><p>{{ loaded && !iframeSrc ? '暂无可用播放地址' : '正在加载播放器…' }}</p></div>
            </div>
            <div class="play__bar">
              <div class="play__info"><RouterLink class="play__title" :to="detailLocation">{{ detail.name }}<span v-if="current.episode" class="play__episode">{{ current.episode }}</span></RouterLink><div class="play__meta"><span v-if="detail.year">{{ detail.year }}</span><span v-if="detail.area">{{ detail.area }}</span><span v-if="detail.cName">{{ detail.cName }}</span><span v-if="detail.remarks">{{ detail.remarks }}</span><span v-if="sourceName">· {{ sourceName }}</span></div></div>
              <div class="play__controls"><button class="chip play__next" type="button" :disabled="!hasNext" @click="nextEpisode">下一集 ›</button><button class="chip" type="button" :aria-pressed="favorite" @click="toggleFavorite"><svg viewBox="0 0 24 24" width="15" height="15" aria-hidden="true"><path d="M6 3h12v18l-6-4-6 4z" :fill="favorite ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="1.5"/></svg>{{ favorite ? '已收藏' : '收藏' }}</button><ShareButton v-if="detail.mid" :url="shareLink" :title="detail.name"/><button class="chip" type="button" :aria-pressed="theater" aria-label="切换影院模式" @click="theater = !theater"><svg viewBox="0 0 24 24" width="15" height="15" aria-hidden="true"><path d="M3 7h18v13H3zM8 2l4 5 4-5" fill="none" stroke="currentColor" stroke-width="1.5"/></svg>{{ theater ? '退出影院' : '影院模式' }}</button><button class="chip" type="button" aria-label="播放报错" @click="reportOpen = true"><svg viewBox="0 0 24 24" width="15" height="15" aria-hidden="true"><path d="M4 21V3c5-4 11 5 16 0v11c-5 5-11-4-16 0" fill="none" stroke="currentColor" stroke-width="1.5"/></svg>报错</button></div>
            </div>
          </div>
          <aside class="play__sidebar" aria-label="选集播放"><div class="play__sidebar-head"><RouterLink :to="detailLocation">{{ detail.name }}</RouterLink><span>{{ detail.remarks }}</span></div><EpisodePicker compact picker-id="play" :sources="sources" :active-source="activeSource" :current-index="currentIndex" @source="changeSource" @episode="playEpisode"/></aside>
        </div>
      </div>
    </div>
    <div class="shell play__below">
      <div>
        <section v-if="description" class="play__story"><h2>剧情简介</h2><p>{{ description }}</p><RouterLink :to="detailLocation">查看完整详情 ›</RouterLink></section>
        <FilmComments v-if="detail.mid" :mid="detail.mid" :episode="currentIndex < 0 ? 0 : currentIndex"/>
      </div>
      <aside class="play__related">
        <RouterLink v-if="detail.mid" class="play__card panel" :to="detailLocation"><img v-if="detail.picture" :src="detail.picture" :alt="detail.name"/><div><h3>{{ detail.name }}</h3><p>主演：{{ detail.actor || '暂无信息' }}</p><span v-if="detail.updateTime">更新于 {{ detail.updateTime }}</span></div></RouterLink>
        <h3 v-if="relate.length" class="play__related-title">相关推荐</h3><RouterLink v-for="film in relate.slice(0, 6)" :key="film.mid" class="play__recommendation" :to="{ path: '/vod/detail', query: { id: film.mid } }"><img :src="film.picture" :alt="film.name" loading="lazy"/><div><p>{{ film.name }}</p><span>{{ film.remarks }}</span></div></RouterLink>
      </aside>
    </div>
    <section v-if="relate.length" class="shell section"><SectionHeader title="猜你喜欢" :to="`/vod/type/${detail.pid || 1}`"/><PosterRail :list="relate"/></section>
    <UiDialog v-model="reportOpen" title="播放报错" width="480px"><p>影片：{{ detail.name }} {{ current.episode }} · {{ sourceName }}</p><p class="play__report-hint">播放失败时可先尝试切换线路。问题会附带当前影片、集数和线路信息。</p><textarea v-model="reportText" class="play__report-input" maxlength="1000" placeholder="请描述遇到的问题（如无法播放、卡顿、音画不同步）" aria-label="问题描述"/><template #footer><button class="btn btn-ghost" type="button" @click="reportOpen = false">取消</button><button class="btn btn-primary" type="button" :disabled="reporting" @click="submitReport">{{ reporting ? '提交中…' : '提交反馈' }}</button></template></UiDialog>
  </div>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ApiGet } from '@/utils/request'
import { setPageTitle } from '@/utils/pageTitle'
import { authState, getToken } from '@/utils/token'
import type { HistoryEntry } from '@/utils/userMedia'
import { cookieUtil, COOKIE_KEY_MAP } from '@/utils/cookie'
import { mediaApi, playUrl } from '@/utils/userMedia'
import { toast } from '@/utils/toast'
import SectionHeader from '@/components/media/SectionHeader.vue'
import PosterRail from '@/components/media/PosterRail.vue'
import EpisodePicker from '@/components/media/EpisodePicker.vue'
import UiDialog from '@/components/ui/UiDialog.vue'
import { plainText } from '@/utils/format'
import FilmComments from '@/components/media/FilmComments.vue'
import ShareButton from '@/components/media/ShareButton.vue'
import JuliangShare from '@/components/media/JuliangShare.vue'
import { buildPlayerUrl, isJuliangShare, matchingProgress } from '@/utils/juliangPlayer'
import { loadSiteConfig } from '@/utils/siteConfig'
const route = useRoute(); const router = useRouter()
const theater = ref(false)
// 后台可配置的播放器地址, 为空时使用内置的巨量解析入口
const playerUrl = ref<string>()
const reportOpen = ref(false)
const reportText = ref('')
const reporting = ref(false)
const loaded = ref(false); const activeSource = ref<string | number>(''); const current = ref<Record<string, any>>({}); const currentUrl = ref(''); const detail = ref<Record<string, any>>({}); const relate = ref<any[]>([]); const favorite = ref(false)
let loadSeq = 0
const sources = computed<any[]>(() => Array.isArray(detail.value.list) ? detail.value.list : [])
const currentPlayFrom = computed(() => sources.value.find(s => String(s.id) === String(activeSource.value))?.playFrom || '')
// 解析线路等后台配置就绪再加载，避免先把片源发往默认解析站。
const iframeSrc = computed(() => buildPlayerUrl(currentUrl.value, currentPlayFrom.value, playerUrl.value))
const currentEpisodes = computed<any[]>(() => { const s = sources.value.find((x) => String(x.id) === String(activeSource.value)) || sources.value[0]; return Array.isArray(s?.linkList) ? s.linkList : [] })
const description = computed(() => plainText(detail.value.content))
const detailLocation = computed(() => ({ path: '/vod/detail', query: { id: String(detail.value.mid) } }))
const sourceName = computed(() => sources.value.find(source => String(source.id) === String(activeSource.value))?.name || '')
const submitReport = async () => {
  if (!isLoggedIn()) { toast.info('登录后即可提交报错'); return }
  if (!reportText.value.trim()) { toast.info('请先填写问题描述'); return }
  const content = `[播放报错] ${sourceName.value} ${current.value.episode || ''}：${reportText.value.trim()}`
  if (Array.from(content.trim()).length > 1000) { toast.info('报错内容过长，请缩短描述（含线路及集数最多 1000 字）'); return }
  reporting.value = true
  try {
    await mediaApi.comment(detail.value.mid, Math.max(0, currentIndex.value), content)
    toast.success('报错已提交至评论区，管理员可查看处理')
    reportOpen.value = false; reportText.value = ''
  } catch { /* 请求层提示错误 */ } finally { reporting.value = false }
}
const currentIndex = computed(() => currentEpisodes.value.findIndex((e) => e.link === currentUrl.value))
const hasNext = computed(() => currentIndex.value >= 0 && currentIndex.value < currentEpisodes.value.length - 1)
const shareLink = computed(() => playUrl(detail.value.mid, activeSource.value, currentIndex.value < 0 ? 0 : currentIndex.value))
const isLoggedIn = () => Boolean(getToken()?.value)
const resumeSeconds = ref(0)
let lastSync = 0
const updateProgress = (value: { progress: number; duration: number }) => {
  if (!playingEntry || playingUser !== authState.user?.id) return
  playingEntry.progress = value.progress
  if (value.duration || playingEntry.duration < value.progress) playingEntry.duration = value.duration
  if (Date.now() - lastSync >= 15000) {
    lastSync = Date.now()
    void saveServerHistory()
  }
}
let playingEntry: HistoryEntry | null = null
let playingUser: number | undefined
let historyWrites: Promise<unknown> = Promise.resolve()
let disposed = false
const stopPlayer = () => { playingEntry = null; currentUrl.value = '' }
const saveServerHistory = () => {
  if (!isLoggedIn() || !playingEntry || playingUser !== authState.user?.id) return historyWrites
  const entry = { ...playingEntry }
  const owner = playingUser
  // 串行保存快照，防止旧集的慢请求覆盖新集记录。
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
const setupPlayer = (url: string, history: HistoryEntry | null = null) => {
  currentUrl.value = url
  const saved = matchingProgress(history, String(detail.value.mid), String(activeSource.value), currentIndex.value)
  resumeSeconds.value = saved?.progress || 0
  lastSync = 0
  playingEntry = iframeSrc.value ? { mid: detail.value.mid, sourceId: String(activeSource.value), episodeIndex: currentIndex.value, episode: String(current.value.episode || ''), progress: resumeSeconds.value, duration: saved?.duration || 0 } : null
  playingUser = authState.user?.id
}
const applyEpisode = async (index: number, replace = true, history: HistoryEntry | null = null) => {
  const ep = currentEpisodes.value[index]; if (!ep) return
  if (playingEntry) saveHistory()
  current.value = ep
  ++loadSeq
  setupPlayer(ep.link, history)
  saveHistory()
  if (replace) await router.replace({ path: '/vod/play', query: { id: String(detail.value.mid), sid: String(activeSource.value), ep: String(index) } })
}
const playEpisode = (index: number) => { if (index >= 0) void applyEpisode(index) }
const changeSource = (id: string | number) => { activeSource.value = id; void applyEpisode(0) }
const nextEpisode = () => { if (hasNext.value) void applyEpisode(currentIndex.value + 1) }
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
    if (route.path === '/vod/play' && String(route.query.id ?? '') === id && detail.value.name) {
      setPageTitle(`${detail.value.name} · 在线播放`)
    }
    activeSource.value = requestedSource || data.currentPlayFrom || sources.value[0]?.id || ''; current.value = data.current || {}
    let history: HistoryEntry | null = null
    if (isLoggedIn() && detail.value.mid) { try { history = await mediaApi.findHistory(detail.value.mid) } catch { history = null } }
    if (seq !== loadSeq) return
    let source = activeSource.value; let epIndex = requestedEp ?? Number(data.currentEpisode ?? 0)
    if (requestedEp == null && history?.sourceId) { source = history.sourceId; activeSource.value = source; epIndex = Number(history.episodeIndex || 0) }
    if (!sources.value.some(s => String(s.id) === String(activeSource.value))) activeSource.value = sources.value[0]?.id || ''
    if (!currentEpisodes.value[epIndex]) epIndex = 0
    loaded.value = true
    if (currentEpisodes.value[epIndex]) await applyEpisode(epIndex, false, history)
    else if (current.value.link) { setupPlayer(current.value.link, history); saveHistory() }
    if (isLoggedIn() && detail.value.mid) { try { favorite.value = (await mediaApi.checkFavorite(detail.value.mid)).favorite } catch { favorite.value = false } }
  } catch { loaded.value = true }
}
onMounted(load)
onMounted(() => {
  void loadSiteConfig().then((cfg) => { playerUrl.value = String(cfg.playerUrl || '') })
})
watch(() => [route.query.id, route.query.sid, route.query.ep], (value, old) => {
  if (old && value.every((part, index) => part === old[index])) return
  if (String(route.query.id) === String(detail.value.mid) && String(route.query.sid) === String(activeSource.value) && Number(route.query.ep) === currentIndex.value && playingEntry) return
  saveHistory()
  void load()
})
watch(() => authState.user?.id, () => { if (loaded.value && detail.value.mid) void load() })
const flushHistory = () => { if (document.visibilityState === 'hidden') saveHistory() }
onMounted(() => document.addEventListener('visibilitychange', flushHistory))
onBeforeUnmount(() => { disposed = true; loadSeq++; saveHistory(); stopPlayer(); document.removeEventListener('visibilitychange', flushHistory) })
</script>
<style scoped>
/* 播放器、标题操作栏和选集区共用深色背景，下方内容跟随全局日夜主题。 */
.play__cinema { margin-top: -88px; padding: 104px 0 32px; background: #1e1c1a; color: var(--fg); }
.play__breadcrumb { display: flex; flex-wrap: wrap; gap: 9px; margin-bottom: 14px; color: var(--fg-subtle); font-size: 12px; }
.play__layout { display: grid; grid-template-columns: minmax(0, 1fr) 352px; gap: 24px; align-items: stretch; }
.play__main { min-width: 0; }
.play__stage { position: relative; width: 100%; aspect-ratio: 16 / 9; overflow: hidden; border-radius: 20px; background: #000; }
.play__player-container { display: block; width: 100%; height: 100%; border: 0; }
.play__placeholder { position: absolute; inset: 0; display: grid; place-items: center; color: var(--fg-subtle); }
.play__bar { display: flex; align-items: flex-start; justify-content: space-between; gap: 14px; padding-top: 18px; flex-wrap: wrap; }
.play__title { display: inline-flex; flex-wrap: wrap; align-items: baseline; gap: 6px 12px; font: 600 24px/1.4 var(--font-sans); color: var(--fg); overflow-wrap: anywhere; }
.play__episode { font: 14px var(--font-sans); color: var(--fg-muted); }
.play__meta { display: flex; flex-wrap: wrap; gap: 10px; margin-top: 7px; font-size: 13px; color: var(--fg-subtle); }
.play__controls { display: flex; align-items: center; gap: 4px; flex-wrap: wrap; }
.play__controls .chip { min-height: 44px; font-size: 13px; padding-inline: 10px; }
.play__controls :deep(.share__trigger) { color: var(--fg-muted); }
.play__next { border-color: var(--line-strong); background: var(--bg-elevated); }
.play__next:disabled { opacity: .4; cursor: not-allowed; }
.play__sidebar { min-width: 0; border: 1px solid var(--line); border-radius: var(--r-md); background: var(--bg-elevated); overflow: hidden; }
.play__sidebar-head { position: relative; display: flex; flex-direction: column; padding: 14px 18px; border-bottom: 1px solid var(--line); font-size: 14px; }
.play__sidebar-head > span { color: var(--fg-subtle); font-size: 12px; }
.play__below { display: grid; grid-template-columns: minmax(0, 1fr) 320px; gap: 40px; padding-top: 64px; }
.play__story h2 { font: 500 21px var(--font-display); }
.play__story > p { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; margin-top: 12px; font-size: 14px; line-height: 1.8; color: var(--fg-muted); }
.play__story > a { display: inline-block; margin-top: 12px; font-size: 13px; color: var(--accent); }
.play__card { display: flex; gap: 16px; padding: 16px; }
.play__card > img { width: 80px; height: 140px; flex-shrink: 0; object-fit: cover; border-radius: 10px; }
.play__card > div { min-width: 0; }
.play__card h3 { font-size: 14px; margin: 2px 0 8px; }
.play__card p { display: -webkit-box; -webkit-line-clamp: 5; -webkit-box-orient: vertical; overflow: hidden; font-size: 12px; line-height: 1.4; color: var(--fg-subtle); }
.play__card span { display: block; margin-top: 6px; font-size: 12px; color: var(--fg-faint); }
.play__related-title { font-size: 14px; margin: 22px 0 12px; }
.play__recommendation { display: flex; gap: 12px; margin-top: 12px; }
.play__recommendation img { width: 64px; height: 96px; object-fit: cover; border-radius: 7px; }
.play__recommendation p { font-size: 14px; }
.play__recommendation span { font-size: 12px; color: var(--fg-subtle); }
.play__report-hint { margin: 12px 0; font-size: 13px; color: var(--fg-subtle); }
.play__report-input { width: 100%; min-height: 110px; padding: 12px; border: 1px solid var(--line); border-radius: 10px; background: var(--surface-2); color: var(--fg); font: inherit; font-size: 16px; resize: vertical; }
.is-theater .play__layout { grid-template-columns: minmax(0, 1fr); }
.is-theater .play__sidebar { display: none; }
@media (max-width: 1100px) { .play__layout { grid-template-columns: minmax(0, 1fr) 310px; gap: 16px; }.play__below { grid-template-columns: minmax(0, 1fr) 280px; gap: 24px; } }
@media (max-width: 900px) { .play__layout, .play__below { grid-template-columns: minmax(0, 1fr); }.play__sidebar { margin-top: 8px; }.play__related { display: none; }.play__below { padding-top: 32px; }.play__bar { gap: 12px; } }
@media (max-width: 640px) { .play__cinema { margin-top: -72px; padding-top: 88px; }.play__stage { border-radius: 12px; }.play__title { font-size: 23px; }.play__controls { gap: 0; }.play__controls .chip { padding-inline: 8px; } }
</style>
