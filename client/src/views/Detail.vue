<template>
  <div v-if="loaded && !detail.mid" class="shell section"><EmptyState text="影片不存在或已被移除"><RouterLink class="btn btn-primary" to="/">回到首页</RouterLink></EmptyState></div>
  <div v-else-if="loaded" class="detail">
    <div class="detail__backdrop" aria-hidden="true"><img v-if="detail.picture" :src="detail.picture" alt=""/></div>
    <div class="shell detail__inner">
      <nav class="detail__breadcrumb" aria-label="当前位置"><RouterLink to="/">首页</RouterLink><span>/</span><RouterLink :to="`/vod/type/${detail.pid || 1}`">{{ detail.cName || '片库' }}</RouterLink><span>/</span><span>{{ detail.name }}</span></nav>
      <div class="detail__head">
        <div class="detail__poster"><img v-if="detail.picture" :src="detail.picture" :alt="detail.name" @error="onImgError"/><div v-else class="detail__poster-fallback">{{ (detail.name || '?').slice(0, 1) }}</div></div>
        <div class="detail__intro">
          <span v-if="detail.remarks" class="detail__status">{{ detail.remarks }}</span>
          <h1 class="detail__title">{{ detail.name }}</h1>
          <p v-if="aliasLine" class="detail__alias">{{ aliasLine }}</p>
          <div class="detail__meta"><span v-if="detail.year">{{ detail.year }}</span><span v-if="detail.area">{{ detail.area }}</span><span v-if="detail.language">{{ detail.language }}</span><span v-if="detail.hits != null">{{ detail.hits }} 次播放</span></div>
          <div class="detail__chips"><RouterLink v-for="tag in classTags" :key="tag" class="detail__status" :to="{ path: `/vod/type/${detail.pid || 1}`, query: { Category: String(detail.cid) } }">{{ tag }}</RouterLink></div>
          <div class="detail__actions">
            <RouterLink class="btn btn-primary detail__watch" :to="{ path: '/vod/play', query: { id: String(detail.mid), sid: sources[0]?.id ?? 0, ep: 0 } }">立即播放 <span class="orb">▶</span></RouterLink>
            <RouterLink v-if="historyEntry" class="btn btn-ghost" :to="historyLocation">继续观看 <span v-if="historyEntry.episode">{{ historyEntry.episode }}</span></RouterLink>
            <button class="btn btn-ghost" type="button" :aria-pressed="favorite" @click="toggleFavorite"><svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true"><path :fill="favorite ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="1.6" d="M6 3h12v18l-6-4-6 4z"/></svg>{{ favorite ? '已收藏' : '收藏' }}</button>
            <ShareButton v-if="detail.mid" :url="shareLink" :title="detail.name"/>
          </div>
          <div v-if="description" class="detail__summary"><p class="detail__desc" :class="{ 'is-open': expanded }">{{ description }}</p><button class="detail__more" type="button" :aria-expanded="expanded" @click="expanded = !expanded">{{ expanded ? '收起简介' : '展开全部' }}</button></div>
          <dl v-if="hasFacts" class="detail__facts">
            <div v-if="detail.director"><dt>导演</dt><dd>{{ people(detail.director) }}</dd></div>
            <div v-if="detail.actor"><dt>主演</dt><dd>{{ people(detail.actor) }}</dd></div>
            <div v-if="detail.releaseDate && String(detail.releaseDate) !== String(detail.year)"><dt>首播</dt><dd>{{ detail.releaseDate }}</dd></div>
            <div v-if="detail.updateTime"><dt>更新</dt><dd>{{ detail.updateTime }}</dd></div>
            <div v-if="Number(detail.dbScore) > 0"><dt>评分</dt><dd>{{ detail.dbScore }}</dd></div>
          </dl>
        </div>
      </div>
      <section class="episodes section"><div class="episodes__head"><h2 class="display-md">选集播放</h2></div><EpisodePicker :sources="sources" :active-source="activeSource" :mid="detail.mid" @source="activeSource = $event"/></section>
      <section v-if="relate.length" class="section"><SectionHeader title="猜你喜欢" :to="`/vod/type/${detail.pid || 1}`"/><PosterRail :list="relate"/></section>
      <FilmComments v-if="detail.mid" :mid="detail.mid" :episode="0"/>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ApiGet } from '@/utils/request'
import { setPageTitle } from '@/utils/pageTitle'
import { getToken } from '@/utils/token'
import { mediaApi, type HistoryEntry } from '@/utils/userMedia'
import { toast } from '@/utils/toast'
import SectionHeader from '@/components/media/SectionHeader.vue'
import PosterRail from '@/components/media/PosterRail.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import ShareButton from '@/components/media/ShareButton.vue'
import EpisodePicker from '@/components/media/EpisodePicker.vue'
import FilmComments from '@/components/media/FilmComments.vue'
import { plainText } from '@/utils/format'

const route = useRoute()
const loaded = ref(false)
const expanded = ref(false)
const activeSource = ref<string | number>('')
const favorite = ref(false)
const historyEntry = ref<HistoryEntry | null>(null)
const detail = ref<Record<string, any>>({})
const relate = ref<any[]>([])
const sources = computed<any[]>(() => Array.isArray(detail.value.list) ? detail.value.list : [])
const shareLink = computed(() => `${window.location.origin}/vod/detail?id=${detail.value.mid}`)
const historyLocation = computed(() => ({ path: '/vod/play', query: { id: String(detail.value.mid), sid: String(historyEntry.value?.sourceId ?? sources.value[0]?.id ?? 0), ep: String(historyEntry.value?.episodeIndex ?? 0), resume: '1' } }))
const aliasLine = computed(() => detail.value.subTitle || (detail.value.enName !== detail.value.name ? detail.value.enName : '') || '')
const description = computed(() => plainText(detail.value.content))
const people = (value: string) => String(value).split(/[,，/、]/).map(v => v.trim()).filter(Boolean).join(' / ')
const hasFacts = computed(() => { const d = detail.value; return Boolean(d.director || d.actor || d.releaseDate || d.updateTime || Number(d.dbScore) > 0) })
const classTags = computed(() => [...new Set([...String(detail.value.classTag || '').split(/[,/、|]/).map(s => s.trim()).filter(Boolean), detail.value.cName].filter(Boolean))])
const onImgError = (event: Event) => { (event.target as HTMLImageElement).style.opacity = '0' }
const toggleFavorite = async () => {
  if (!getToken()) { toast.info('登录后即可收藏'); return }
  try { const result = await mediaApi.favorite(detail.value.mid, !favorite.value); favorite.value = result.favorite; toast.success(favorite.value ? '已加入收藏' : '已取消收藏') } catch { /* 请求层提示错误 */ }
}
let loadSequence = 0
const load = async (id: string) => {
  const sequence = ++loadSequence
  loaded.value = false
  expanded.value = false
  detail.value = {}; relate.value = []; historyEntry.value = null; favorite.value = false
  if (!id) { loaded.value = true; return }
  try {
    const resp: any = await ApiGet('/filmDetail', { id })
    if (sequence !== loadSequence) return
    if (resp?.code === 0) {
      detail.value = resp.data?.detail || {}; relate.value = resp.data?.relate || []; activeSource.value = sources.value[0]?.id ?? ''
      if (route.path === '/vod/detail' && String(route.query.id ?? '') === id && detail.value.name) {
        setPageTitle(detail.value.name)
      }
      if (getToken() && detail.value.mid) {
        const [history, saved] = await Promise.allSettled([mediaApi.findHistory(detail.value.mid), mediaApi.checkFavorite(detail.value.mid)])
        if (sequence !== loadSequence) return
        historyEntry.value = history.status === 'fulfilled' ? history.value : null
        favorite.value = saved.status === 'fulfilled' ? saved.value.favorite : false
      }
    }
  } catch { /* 请求层提示错误 */ }
  if (sequence === loadSequence) loaded.value = true
}
onMounted(() => load(String(route.query.id ?? '')))
watch(() => route.query.id, id => load(String(id ?? '')))
</script>

<style scoped>
.detail { position: relative; padding-top: 12px; }
.detail__backdrop { position: absolute; inset: -88px 0 auto; height: 780px; overflow: hidden; pointer-events: none; mask-image: linear-gradient(#000, transparent); }
.detail__backdrop img { width: 100%; height: 100%; object-fit: cover; filter: blur(90px) saturate(.65); transform: scale(1.15); opacity: .18; }
.detail__inner { position: relative; }
.detail__breadcrumb { display: flex; flex-wrap: wrap; gap: 10px; margin-bottom: 32px; font-size: 12px; color: var(--fg-subtle); }
.detail__head { display: grid; grid-template-columns: 248px minmax(0, 800px); gap: 36px; align-items: start; }
.detail__poster { aspect-ratio: 2 / 3; border-radius: var(--r-md); background: var(--surface-2); box-shadow: var(--shadow-md); overflow: hidden; }
.detail__poster img { width: 100%; height: 100%; object-fit: cover; }
.detail__poster-fallback { display: grid; place-items: center; height: 100%; font: 56px var(--font-display); }
.detail__status { display: inline-flex; align-items: center; min-height: 23px; padding: 0 9px; border: 1px solid var(--line); border-radius: var(--r-full); background: var(--surface-2); font-size: 12px; color: var(--fg-subtle); }
.detail__title { margin-top: 12px; font: 600 clamp(32px, 3.5vw, 48px)/1.3 var(--font-display); }
.detail__alias { margin-top: 6px; color: var(--fg-subtle); font-size: 14px; }
.detail__meta { display: flex; flex-wrap: wrap; gap: 20px; margin-top: 18px; font-size: 14px; color: var(--fg-muted); }
.detail__chips { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 14px; }
.detail__actions { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; margin-top: 32px; }
.detail__actions .btn { height: 52px; }
.detail__watch { padding-right: 12px; }
.orb { display: grid; place-items: center; width: 32px; height: 32px; margin-left: 4px; border-radius: 50%; background: rgb(255 255 255 / .15); font-size: 12px; }
.detail__summary { margin-top: 30px; }
.detail__desc { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; font-size: 15px; line-height: 1.8; color: var(--fg-muted); }
.detail__desc.is-open { display: block; }
.detail__more { margin-top: 8px; font-size: 13px; color: var(--accent); }
.detail__facts { margin: 26px 0 0; }
.detail__facts > div { display: grid; grid-template-columns: 72px minmax(0, 1fr); gap: 0; padding: 10px 0; border-top: 1px solid var(--line); font-size: 14px; line-height: 1.55; }
.detail__facts > div:last-child { border-bottom: 1px solid var(--line); }
.detail__facts dt { color: var(--fg-subtle); }
.detail__facts dd { margin: 0; color: var(--fg-muted); overflow-wrap: anywhere; }
.episodes__head { margin-bottom: 16px; }
.episodes__head h2 { font: 600 24px/1.4 var(--font-sans); }
@media (max-width: 1000px) { .detail__head { grid-template-columns: 240px minmax(0, 1fr); gap: 28px; } }
@media (max-width: 640px) {
  .detail__breadcrumb { margin-bottom: 20px; font-size: 12px; }
  .detail__head { display: block; position: relative; }
  .detail__poster { position: absolute; top: 0; left: 0; width: 88px; }
  .detail__intro { min-width: 0; }
  .detail__intro > .detail__status { margin-left: 104px; }
  .detail__title, .detail__alias, .detail__meta, .detail__chips { margin-left: 104px; overflow-wrap: anywhere; }
  .detail__title { font-size: 25px; margin-top: 8px; }
  .detail__alias { display: none; }
  .detail__meta { gap: 6px 12px; margin-top: 10px; font-size: 12px; }
  .detail__chips { margin-top: 8px; min-height: 24px; }
  .detail__actions { margin-top: 24px; gap: 8px; }
  .detail__actions .btn { height: 44px; padding-inline: 16px; }
  .detail__summary { margin-top: 22px; }
  .detail__facts > div { grid-template-columns: 56px minmax(0, 1fr); }
}
</style>
