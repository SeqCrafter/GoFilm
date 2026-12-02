<template>
  <div v-if="loaded && !detail.mid" class="shell section">
    <EmptyState text="影片不存在或已被移除">
      <RouterLink class="btn btn-primary" to="/">回到首页</RouterLink>
    </EmptyState>
  </div>

  <div v-else-if="loaded" class="detail">
    <div class="detail__backdrop">
      <img v-if="detail.picture" :src="detail.picture" alt="" aria-hidden="true"/>
      <span class="detail__backdrop-fade"/>
    </div>

    <div class="shell detail__inner">
      <div class="detail__head">
        <div class="detail__poster">
          <img v-if="detail.picture" :src="detail.picture" :alt="detail.name" @error="onImgError"/>
          <div v-else class="detail__poster-fallback">{{ (detail.name || '?').slice(0, 1) }}</div>
        </div>

        <div class="detail__intro">
          <div class="detail__tags">
            <span class="pill pill--accent">编辑精选</span>
            <span v-if="detail.remarks" class="pill">{{ detail.remarks }}</span>
            <span v-if="detail.year" class="pill">{{ String(detail.year).slice(0, 4) }}</span>
            <span v-if="detail.area" class="pill">{{ detail.area }}</span>
            <span v-if="detail.language" class="pill">{{ detail.language }}</span>
          </div>

          <h1 class="display-md detail__title">{{ detail.name }}</h1>
          <p v-if="aliasLine" class="detail__alias">{{ aliasLine }}</p>

          <div class="detail__chips">
            <RouterLink
                v-for="t in classTags"
                :key="t"
                class="chip"
                :to="{ path: `/vod/type/${detail.pid}`, query: { Category: String(detail.cid) } }"
            >{{ t }}
            </RouterLink>
          </div>

          <p v-if="detail.content" class="detail__desc" :class="{ 'is-open': expanded }" v-html="detail.content"/>

          <div class="detail__actions">
            <RouterLink
                class="btn btn-primary"
                :to="{ path: '/vod/play', query: { id: String(detail.mid), sid: sources[0]?.id ?? 0, ep: 0 } }"
            >
              <span class="orb">
                <svg viewBox="0 0 24 24" width="11" height="11" aria-hidden="true">
                  <path fill="currentColor" d="M9 6.5l9 5.5-9 5.5z"/>
                </svg>
              </span>
              立即播放
            </RouterLink>
            <RouterLink v-if="historyEntry" class="btn btn-ghost" :to="historyLocation">
              继续观看 <span v-if="historyEntry.episode">{{ historyEntry.episode }}</span>
            </RouterLink>
            <button class="btn btn-ghost" type="button" @click="toggleFavorite">
              <svg viewBox="0 0 24 24" width="15" height="15" aria-hidden="true">
                <path :fill="favorite ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="1.7" d="M12 20.2s-7.2-4.1-8.7-8.5C2 7.9 4.1 4.8 7.5 4.8c1.8 0 3.4 1 4.5 2.4 1.1-1.4 2.7-2.4 4.5-2.4 3.4 0 5.5 3.1 4.2 6.9-1.5 4.4-8.7 8.5-8.7 8.5z"/>
              </svg>
              {{ favorite ? '已收藏' : '收藏' }}
            </button>
            <ShareButton v-if="detail.mid" :url="shareLink" :title="detail.name"/>
          </div>
        </div>
      </div>

      <dl v-if="hasFacts" class="detail__facts">
        <div v-if="detail.director" class="detail__fact">
          <dt>导演</dt>
          <dd>{{ detail.director }}</dd>
        </div>
        <div v-if="detail.actor" class="detail__fact">
          <dt>主演</dt>
          <dd>{{ detail.actor }}</dd>
        </div>
        <div v-if="detail.releaseDate" class="detail__fact">
          <dt>首播</dt>
          <dd>{{ detail.releaseDate }}</dd>
        </div>
        <div v-if="detail.updateTime" class="detail__fact">
          <dt>更新</dt>
          <dd>{{ detail.updateTime }}</dd>
        </div>
        <div v-if="detail.dbScore" class="detail__fact">
          <dt>评分</dt>
          <dd class="detail__score">{{ detail.dbScore }}</dd>
        </div>
      </dl>

      <!-- 选集 -->
      <section class="episodes section">
        <div class="episodes__head">
          <div>
            <span class="eyebrow">Episodes</span>
            <h2 class="display-md episodes__title">选集播放</h2>
          </div>
          <input v-model="episodeQuery" class="episodes__search" type="search" placeholder="搜索集数"/>
        </div>

        <div v-if="sources.length > 1" class="episodes__tabs">
          <button
              v-for="s in sources"
              :key="s.id"
              type="button"
              class="chip"
              :class="{ 'is-active': s.id === activeSource }"
              @click="activeSource = s.id"
          >{{ s.name }}
          </button>
        </div>

        <div v-if="filteredEpisodes.length" class="episodes__grid">
          <RouterLink
              v-for="(e, i) in filteredEpisodes"
              :key="i"
              class="episodes__item"
              :to="{ path: '/vod/play', query: { id: String(detail.mid), sid: activeSource, ep: episodeIndex(i) } }"
          >{{ e.episode }}</RouterLink>
        </div>
        <EmptyState v-else text="暂无选集信息"/>

        <button v-if="detail.content && detail.content.length > 200" class="episodes__more" type="button"
                @click="expanded = !expanded">
          {{ expanded ? '收起简介' : '展开简介' }}
        </button>
      </section>

      <!-- 相关推荐 -->
      <section v-if="relate.length" class="section">
        <SectionHeader title="猜你喜欢" eyebrow="More Like This" :to="`/vod/type/${detail.pid || 1}`"/>
        <PosterRail :list="relate"/>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ApiGet } from '@/utils/request'
import { getToken } from '@/utils/token'
import { mediaApi, playUrl, type HistoryEntry } from '@/utils/userMedia'
import { toast } from '@/utils/toast'
import SectionHeader from '@/components/media/SectionHeader.vue'
import PosterRail from '@/components/media/PosterRail.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import ShareButton from '@/components/media/ShareButton.vue'

const route = useRoute()
const loaded = ref(false)
const expanded = ref(false)
const episodeQuery = ref('')
const activeSource = ref<string | number>('')
const favorite = ref(false)
const historyEntry = ref<HistoryEntry | null>(null)

const detail = ref<Record<string, any>>({})
const relate = ref<any[]>([])

const sources = computed<any[]>(() => (Array.isArray(detail.value.list) ? detail.value.list : []))
const shareLink = computed(() => playUrl(detail.value.mid, sources.value[0]?.id ?? 0, 0))
const historyLocation = computed(() => ({ path: '/vod/play', query: { id: String(detail.value.mid), sid: String(historyEntry.value?.sourceId ?? sources.value[0]?.id ?? 0), ep: String(historyEntry.value?.episodeIndex ?? 0), resume: '1' } }))

const aliasLine = computed(() => {
  const d = detail.value
  return [d.name, d.subTitle, d.enName].filter(Boolean).join(' / ')
})

// 存在任意一个影片信息时才展示信息栏
const hasFacts = computed(() => {
  const d = detail.value
  return Boolean(d.director || d.actor || d.releaseDate || d.updateTime || d.dbScore)
})

const classTags = computed(() => {
  const t = String(detail.value.classTag ?? '')
  return t ? t.split(/[,/、|]/).map((s) => s.trim()).filter(Boolean) : []
})

const currentEpisodes = computed<any[]>(() => {
  const s = sources.value.find((x) => x.id === activeSource.value) || sources.value[0]
  return Array.isArray(s?.linkList) ? s.linkList : []
})

const filteredEpisodes = computed(() => {
  const kw = episodeQuery.value.trim()
  if (!kw) return currentEpisodes.value
  return currentEpisodes.value.filter((e) => String(e.episode ?? '').includes(kw))
})

// 计算筛选后的真实集数下标
const episodeIndex = (i: number) => {
  const target = filteredEpisodes.value[i]
  return currentEpisodes.value.indexOf(target)
}

const onImgError = (e: Event) => {
  const el = e.target as HTMLImageElement
  el.style.opacity = '0'
}

const toggleFavorite = async () => {
  if (!getToken()) { toast.info('登录后即可收藏'); return }
  try {
    const result = await mediaApi.favorite(detail.value.mid, !favorite.value)
    favorite.value = result.favorite
    toast.success(favorite.value ? '已加入收藏' : '已取消收藏')
  } catch { /* API layer reports failure */ }
}

const load = async (id: string) => {
  if (!id) { loaded.value = true; return }
  try {
    const resp: any = await ApiGet('/filmDetail', { id })
    if (resp?.code === 0) {
      detail.value = resp.data?.detail || {}
      relate.value = resp.data?.relate || []
      activeSource.value = sources.value[0]?.id ?? ''
      historyEntry.value = null
      favorite.value = false
      if (getToken() && detail.value.mid) {
        try { historyEntry.value = await mediaApi.findHistory(detail.value.mid) } catch { historyEntry.value = null }
        try { favorite.value = (await mediaApi.checkFavorite(detail.value.mid)).favorite } catch { favorite.value = false }
      }
    }
  } catch { /* request layer reports failure */ }
  loaded.value = true
}

onMounted(() => load(String(route.query.id ?? '')))
watch(() => route.query.id, (id) => {
  if (id) load(String(id))
})
</script>

<style scoped>
.detail {
  position: relative;
  padding-top: 2rem;
}

.detail__backdrop {
  position: absolute;
  inset: 0 0 auto;
  height: 420px;
  overflow: hidden;
  z-index: 0;
}

.detail__backdrop img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  filter: blur(38px) saturate(1.1);
  transform: scale(1.12);
  opacity: .55;
}

.detail__backdrop-fade {
  position: absolute;
  inset: 0;
  background: linear-gradient(to bottom, rgb(250 247 241 / .35) 0%, var(--bg) 82%);
}

[data-mode="dark"] .detail__backdrop-fade {
  background: linear-gradient(to bottom, rgb(9 8 7 / .35) 0%, var(--bg) 82%);
}

.detail__inner {
  position: relative;
  z-index: 1;
}

.detail__head {
  display: flex;
  gap: clamp(1.5rem, 3vw, 2.75rem);
  align-items: flex-start;
}

.detail__poster {
  flex: 0 0 260px;
  aspect-ratio: 2 / 3;
  border-radius: var(--r-lg);
  overflow: hidden;
  background: var(--surface-2);
  border: 1px solid var(--line);
  box-shadow: var(--shadow-lg);
}

.detail__poster img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.detail__poster-fallback {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  font-family: var(--font-display);
  font-size: 56px;
  color: var(--fg-faint);
}

.detail__intro {
  flex: 1 1 auto;
  min-width: 0;
}

.detail__tags {
  display: flex;
  flex-wrap: wrap;
  gap: .4rem;
  margin-bottom: .9rem;
}

.pill {
  display: inline-flex;
  align-items: center;
  height: 26px;
  padding: 0 .7rem;
  font-size: 12px;
  color: var(--fg-muted);
  border-radius: var(--r-full);
  border: 1px solid var(--line-strong);
  background: rgb(255 253 249 / .6);
}

[data-mode="dark"] .pill {
  background: rgb(18 16 13 / .6);
}

.pill--accent {
  color: var(--accent);
  border-color: rgb(var(--glow-rgb) / .55);
}

.detail__title {
  color: var(--fg);
}

.detail__alias {
  margin-top: .5rem;
  font-size: 15px;
  color: var(--fg-subtle);
}

.detail__chips {
  display: flex;
  flex-wrap: wrap;
  gap: .35rem;
  margin-top: .9rem;
}

.detail__desc {
  margin-top: 1rem;
  font-size: 15px;
  line-height: 1.7;
  color: var(--fg-muted);
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.detail__desc.is-open {
  -webkit-line-clamp: unset;
  display: block;
}

.detail__actions {
  display: flex;
  gap: .75rem;
  margin-top: 1.4rem;
  flex-wrap: wrap;
}

.orb {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  margin-left: -.35rem;
  border-radius: var(--r-full);
  background: var(--accent-ink);
  color: var(--accent);
}

.detail__facts {
  display: flex;
  flex-wrap: wrap;
  gap: 1.5rem 2.5rem;
  margin: 2rem 0 0;
  padding: 1.25rem 1.5rem;
  border-radius: var(--r-lg);
  background: var(--bg-elevated);
  border: 1px solid var(--line);
}

.detail__fact {
  display: flex;
  flex-direction: column;
  gap: .15rem;
  min-width: 5rem;
}

.detail__fact dt {
  font-size: 11px;
  font-weight: 600;
  letter-spacing: .18em;
  text-transform: uppercase;
  color: var(--accent);
}

.detail__fact dd {
  margin: 0;
  font-size: 14px;
  color: var(--fg-muted);
  max-width: 24rem;
}

.detail__score {
  font-family: var(--font-display);
  font-size: 20px !important;
  color: var(--accent) !important;
}

/* 选集 */
.episodes__head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1.25rem;
  flex-wrap: wrap;
}

.episodes__title {
  margin-top: .55rem;
}

.episodes__search {
  height: 38px;
  width: 200px;
  padding: 0 1rem;
  font-size: 13.5px;
  color: var(--fg);
  border-radius: var(--r-full);
  border: 1px solid var(--line);
  background: var(--bg-elevated);
  outline: none;
}

.episodes__search:focus {
  border-color: rgb(var(--glow-rgb) / .6);
}

.episodes__tabs {
  display: flex;
  flex-wrap: wrap;
  gap: .35rem;
  margin-bottom: 1rem;
}

.episodes__grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(104px, 1fr));
  gap: .55rem;
}

.episodes__item {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 44px;
  padding: 0 .6rem;
  font-size: 13px;
  color: var(--fg-muted);
  text-align: center;
  border-radius: var(--r-sm);
  border: 1px solid var(--line);
  background: var(--bg-elevated);
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  transition: all .2s var(--ease);
}

.episodes__item:hover {
  color: var(--accent);
  border-color: rgb(var(--glow-rgb) / .6);
  background: var(--surface);
}

.episodes__more {
  margin-top: 1rem;
  font-size: 13px;
  color: var(--accent);
}

@media (max-width: 900px) {
  .detail__head {
    flex-direction: column;
  }

  .detail__poster {
    flex: 0 0 auto;
    width: 170px;
    align-self: center;
  }

  .detail__facts {
    gap: 1rem 1.5rem;
    padding: 1rem;
  }
}
</style>
