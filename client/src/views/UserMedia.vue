<template>
  <div class="shell account section" :class="{ 'account--history': isHistory }">
    <UiPageHead eyebrow="Your Library" :title="isHistory ? '观看记录' : '我的收藏'" :desc="isHistory ? '接着上次的进度继续观看。' : '收藏的影片都在这里。'">
      <button v-if="isHistory && items.length" class="btn btn-ghost" type="button" @click="clearAll">清空记录</button>
    </UiPageHead>
    <div v-if="loading" class="account__state">正在加载…</div>
    <div v-else-if="failed" class="account__state">加载失败 <button class="text-button" type="button" @click="load(1)">重试</button></div>
    <EmptyState v-else-if="!items.length" :text="isHistory ? '还没有观看记录' : '还没有收藏影片'"><RouterLink class="btn btn-primary" to="/">去发现影片</RouterLink></EmptyState>
    <div v-else class="account__grid">
      <article v-for="entry in items" :key="String(entry.mid)" class="media-card">
        <RouterLink class="media-card__poster" :to="detailLocation(entry)">
          <img v-if="movie(entry)?.picture" :src="movie(entry).picture" :alt="movie(entry)?.name || '影片海报'" loading="lazy" @error="hideImage"/>
          <span v-else class="media-card__fallback">{{ (movie(entry)?.name || '影').slice(0, 1) }}</span>
          <span v-if="isHistory && entry.duration > 0" class="media-card__progress"><i :style="{ width: `${progress(entry)}%` }"/></span>
        </RouterLink>
        <div class="media-card__info">
          <RouterLink class="media-card__title line-1" :to="detailLocation(entry)">{{ movie(entry)?.name || `影片 ${entry.mid}` }}</RouterLink>
          <p v-if="isHistory" class="media-card__meta">{{ entry.episode || '继续观看' }}<span v-if="entry.duration"> · {{ mediaTime(entry.progress) }} / {{ mediaTime(entry.duration) }}</span></p>
          <p v-else class="media-card__meta">收藏于 {{ mediaDate(entry.createdAt) }}</p>
          <div class="media-card__actions">
            <RouterLink v-if="isHistory" class="btn btn-primary btn-sm" :to="playLocation(entry)">继续播放</RouterLink>
            <button v-else class="btn btn-ghost btn-sm" type="button" :disabled="busy === String(entry.mid)" @click="removeFavorite(entry)">{{ busy === String(entry.mid) ? '处理中…' : '取消收藏' }}</button>
            <button v-if="isHistory" class="text-button" type="button" @click="removeHistory(entry)">删除</button>
          </div>
        </div>
      </article>
    </div>
    <Pagination v-if="paging.pageCount > 1" :current="paging.current" :page-count="paging.pageCount" @change="load"/>
  </div>
</template>
<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import EmptyState from '@/components/common/EmptyState.vue'
import Pagination from '@/components/common/Pagination.vue'
import UiPageHead from '@/components/ui/UiPageHead.vue'
import { confirm } from '@/utils/confirm'
import { toast } from '@/utils/toast'
import { mediaApi, mediaDate, mediaTime, type FavoriteEntry, type HistoryEntry, type Paging } from '@/utils/userMedia'
const route = useRoute()
const isHistory = computed(() => route.path === '/me/history')
const items = ref<any[]>([])
const paging = ref<Paging>({ current: 1, pageSize: 12, total: 0, pageCount: 1 })
const loading = ref(false); const failed = ref(false); const busy = ref('')
const movie = (entry: any): Record<string, any> => entry?.movie || {}
const progress = (entry: HistoryEntry) => entry.duration ? Math.min(100, Math.round(entry.progress / entry.duration * 100)) : 0
const detailLocation = (entry: HistoryEntry | FavoriteEntry) => ({ path: '/vod/detail', query: { id: String(entry.mid) } })
const playLocation = (entry: HistoryEntry) => ({ path: '/vod/play', query: { id: String(entry.mid), sid: String(entry.sourceId), ep: String(entry.episodeIndex), resume: '1' } })
const hideImage = (event: Event) => ((event.target as HTMLImageElement).style.visibility = 'hidden')
let loadSeq = 0
const load = async (page = 1) => {
  const seq = ++loadSeq
  loading.value = true; failed.value = false
  try {
    const result = isHistory.value ? await mediaApi.history(page) : await mediaApi.favorites(page)
    if (seq !== loadSeq) return
    if (!result.list?.length && page > 1) { await load(page - 1); return }
    items.value = result.list || []; paging.value = result.paging || paging.value
  } catch { if (seq === loadSeq) failed.value = true }
  finally { if (seq === loadSeq) loading.value = false }
}
const removeHistory = async (entry: HistoryEntry) => {
  if (!await confirm({ title: '删除记录', message: '确定删除这条观看记录吗？', danger: true })) return
  try { await mediaApi.deleteHistory(entry.mid); toast.success('记录已删除'); await load(paging.value.current) } catch { /* API layer reports failure */ }
}
const clearAll = async () => {
  if (!await confirm({ title: '清空记录', message: '确定清空全部观看记录吗？此操作不可恢复。', danger: true })) return
  try { await mediaApi.clearHistory(); toast.success('观看记录已清空'); await load(1) } catch { /* API layer reports failure */ }
}
const removeFavorite = async (entry: FavoriteEntry) => {
  busy.value = String(entry.mid)
  try { await mediaApi.favorite(entry.mid, false); toast.success('已取消收藏'); await load(paging.value.current) } catch { /* API layer reports failure */ } finally { busy.value = '' }
}
onMounted(() => load())
watch(isHistory, () => load(1))
</script>
<style scoped>
.account { padding-top: 2rem; }
.account__state { padding: 5rem 0; text-align:center; color:var(--fg-subtle); }
.account__grid { display:grid; grid-template-columns:repeat(4,minmax(0,1fr)); gap:1.5rem 1rem; margin-top:2rem; }
.media-card { min-width:0; overflow:hidden; border:1px solid var(--line); border-radius:var(--r-md); background:var(--bg-elevated); }
/* 观看记录使用紧凑海报卡片，不改变收藏页的布局。 */
.account--history .account__grid { grid-template-columns:repeat(auto-fill,minmax(150px,1fr)); gap:1.25rem 1rem; }
.account--history .media-card { max-width:200px; }
.account--history .media-card__info { padding:.65rem; }
.account--history .media-card__actions { gap:.35rem; margin-top:.6rem; }
.media-card__poster { position:relative; display:block; aspect-ratio:2/3; overflow:hidden; background:var(--surface-2); }
.media-card__poster img { width:100%; height:100%; object-fit:cover; transition:transform .3s var(--ease); }
.media-card__poster:hover img { transform:scale(1.04); }
.media-card__fallback { display:grid; place-items:center; height:100%; font:2.8rem var(--font-display); color:var(--fg-faint); }
.media-card__progress { position:absolute; right:0; bottom:0; left:0; height:4px; background:rgb(0 0 0 / .35); }
.media-card__progress i { display:block; height:100%; background:var(--accent); }
.media-card__info { padding:.85rem; }
.media-card__title { display:block; color:var(--fg); font-size:14px; font-weight:600; }
.media-card__meta { margin:.35rem 0 0; color:var(--fg-subtle); font-size:12px; }
.media-card__actions { display:flex; align-items:center; justify-content:space-between; gap:.5rem; margin-top:.8rem; }
.text-button { color:var(--accent); font-size:12px; }
@media (max-width:900px) { .account__grid { grid-template-columns:repeat(3,minmax(0,1fr)); } }
@media (max-width:600px) { .account__grid { grid-template-columns:repeat(2,minmax(0,1fr)); gap:.8rem; } .media-card__info { padding:.65rem; } }
</style>
