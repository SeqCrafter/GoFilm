<template>
  <div class="browse shell">
    <nav class="crumbs" aria-label="面包屑">
      <RouterLink to="/">首页</RouterLink>
      <span>/</span>
      <span class="crumbs__current">{{ title || '片库' }}</span>
    </nav>

    <header class="browse__head">
      <span class="eyebrow browse__eyebrow" lang="en">Library</span>
      <h1 class="display-md browse__title">{{ title || '片库' }}</h1>
      <p v-if="activeCategoryName && activeCategoryName !== title" class="browse__sub">{{ activeCategoryName }}</p>
    </header>

    <div class="sortbar">
      <div class="sortbar__tabs">
        <button
            v-for="s in sorts"
            :key="s.value"
            type="button"
            class="chip"
            :class="{ 'is-active': params.Sort === s.value }"
            :aria-pressed="params.Sort === s.value"
            @click="setParam('Sort', s.value)"
        >{{ s.name }}</button>
      </div>
      <div class="sortbar__right">
        <span class="sortbar__total">共 {{ page.total }} 部</span>
        <div class="view-toggle" role="group" aria-label="展示方式">
          <button type="button" :class="{ 'is-active': view === 'grid' }" aria-label="网格" :aria-pressed="view === 'grid'" @click="setView('grid')">
            <svg viewBox="0 0 24 24" width="15" height="15" aria-hidden="true">
              <path fill="none" stroke="currentColor" stroke-width="1.6" d="M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z"/>
            </svg>
          </button>
          <button type="button" :class="{ 'is-active': view === 'list' }" aria-label="列表" :aria-pressed="view === 'list'" @click="setView('list')">
            <svg viewBox="0 0 24 24" width="15" height="15" aria-hidden="true">
              <path fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"
                    d="M9 6h11M9 12h11M9 18h11M4.5 6h.01M4.5 12h.01M4.5 18h.01"/>
            </svg>
          </button>
        </div>
      </div>
    </div>

    <div class="browse__body">
      <!-- 左侧筛选 -->
      <aside class="filters">
        <button class="filters__toggle" type="button" :aria-expanded="filtersOpen" aria-controls="browse-filters" @click="filtersOpen = !filtersOpen">
          筛选
          <span v-if="activeFilterCount" class="filters__badge">{{ activeFilterCount }}</span>
          <svg :class="{ 'is-open': filtersOpen }" viewBox="0 0 24 24" width="13" height="13" aria-hidden="true">
            <path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" d="M6 9l6 6 6-6"/>
          </svg>
        </button>
        <div id="browse-filters" class="filters__groups" :class="{ 'is-open': filtersOpen }">
          <section v-for="g in filterGroups" :key="g.key" class="filters__group">
            <h2 class="filters__label">{{ g.label }}</h2>
            <div class="filters__chips">
              <button
                  v-for="opt in g.options"
                  :key="String(opt.Value)"
                  type="button"
                  class="chip"
                  :class="{ 'is-active': String(params[g.key] ?? '') === String(opt.Value) }"
                  :aria-pressed="String(params[g.key] ?? '') === String(opt.Value)"
                  @click="setParam(g.key, opt.Value)"
              >{{ g.key === 'Category' && !opt.Value ? (title || opt.Name) : opt.Name }}</button>
            </div>
          </section>
        </div>
      </aside>

      <!-- 右侧影片 -->
      <section class="browse__main">
        <template v-if="list.length">
          <div v-if="view === 'grid'" class="grid">
            <PosterCard v-for="m in list" :key="m.id" :item="m" show-class/>
          </div>
          <div v-else class="rows">
            <RouterLink
                v-for="m in list"
                :key="m.id"
                class="row"
                :to="{ path: '/vod/detail', query: { id: String(m.id) } }"
            >
              <span class="row__poster">
                <img v-if="m.picture" :src="m.picture" :alt="m.name" loading="lazy"/>
              </span>
              <span class="row__body">
                <span class="row__title line-1">{{ m.name }}</span>
                <span class="row__meta line-1">{{ metaOf(m) }}</span>
                <span v-if="m.actor" class="row__meta line-1">主演：{{ m.actor }}</span>
                <span class="row__desc line-2">{{ plain(m.blurb) }}</span>
              </span>
              <span v-if="m.remarks" class="row__state">{{ m.remarks }}</span>
            </RouterLink>
          </div>
        </template>
        <EmptyState v-else-if="loaded" text="没有符合条件的影片"/>

        <Pagination :current="page.current" :page-count="page.pageCount" @change="goPage"/>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ApiGet } from '@/utils/request'
import { setPageTitle } from '@/utils/pageTitle'
import PosterCard from '@/components/media/PosterCard.vue'
import Pagination from '@/components/common/Pagination.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const VIEW_KEY = 'gofilm.browse.view'
const FILTER_KEYS = ['Category', 'Plot', 'Area', 'Language', 'Year']

const route = useRoute()
const router = useRouter()

const title = ref('')
const list = ref<any[]>([])
const loaded = ref(false)
const filtersOpen = ref(false)
const page = reactive({ current: 1, pageCount: 0, total: 0 })
const params = reactive<Record<string, string>>({ Category: '', Plot: '', Area: '', Language: '', Year: '', Sort: 'update_stamp' })
const searchMeta = ref<Record<string, any>>({})

const readView = () => {
  try {
    return localStorage.getItem(VIEW_KEY) === 'list' ? 'list' : 'grid'
  } catch {
    return 'grid'
  }
}
const view = ref<'grid' | 'list'>(readView())
const setView = (v: 'grid' | 'list') => {
  view.value = v
  try {
    localStorage.setItem(VIEW_KEY, v)
  } catch { /* 无痕模式等不可写时忽略 */ }
}

// 排序项与后端 parseSortOrder 支持的字段一致
const sorts = [
  { name: '最近更新', value: 'update_stamp' },
  { name: '最新上架', value: 'release_stamp' },
  { name: '最多播放', value: 'hits' },
  { name: '最高评分', value: 'score' }
]

const filterGroups = computed(() => {
  const meta = searchMeta.value
  const tags = meta?.tags || {}
  const titles: Record<string, string> = { ...(meta?.titles || {}), Category: '分类', Plot: '类型' }
  return FILTER_KEYS
      .filter((k) => Array.isArray(tags[k]) && tags[k].length > 1)
      .map((k) => ({ key: k, label: titles[k] || k, options: tags[k] as { Name: string, Value: string }[] }))
})

const activeCategoryName = computed(() => {
  const opts = (searchMeta.value?.tags?.Category || []) as any[]
  const hit = opts.find((o) => o.Value && String(o.Value) === params.Category)
  return hit?.Name || ''
})

const activeFilterCount = computed(() => FILTER_KEYS.filter((k) => params[k]).length)

const plain = (s: any) => String(s ?? '').replace(/<[^>]*>/g, '').trim() || '暂无简介'
const metaOf = (m: any) =>
    [String(m.year ?? '').slice(0, 4), String(m.area ?? '').split(',')[0], m.cName].filter((s) => s && s !== '0').join(' · ')

const pushQuery = (p: number) => {
  const query: Record<string, string> = {}
  for (const k of Object.keys(params)) {
    if (params[k] && !(k === 'Sort' && params[k] === 'update_stamp')) query[k] = params[k]
  }
  if (p > 1) query.current = String(p)
  router.push({ path: `/vod/type/${route.params.pid ?? 1}`, query })
}

const setParam = (key: string, value: any) => {
  params[key] = String(value ?? '')
  pushQuery(1)
}

const goPage = (p: number) => {
  pushQuery(p)
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

const load = () => {
  const pid = String(route.params.pid ?? 1)
  const requestPath = route.fullPath
  const q = route.query
  for (const k of Object.keys(params)) {
    params[k] = String(q[k] ?? (k === 'Sort' ? 'update_stamp' : ''))
  }
  ApiGet('/filmClassifySearch', { Pid: pid, ...params, current: q.current ?? 1 }).then((resp: any) => {
    if (route.fullPath !== requestPath) return
    loaded.value = true
    if (resp?.code !== 0) {
      list.value = []
      page.total = 0
      page.pageCount = 0
      return
    }
    const data = resp.data || {}
    title.value = data.title?.name || ''
    setPageTitle(title.value || '片库')
    searchMeta.value = data.search || {}
    list.value = data.list || []
    page.current = Number(data.page?.current ?? 1)
    page.pageCount = Number(data.page?.pageCount ?? 0)
    page.total = Number(data.page?.total ?? 0)
  })
}

onMounted(load)
watch(() => route.fullPath, () => {
  if (route.path.startsWith('/vod/type/')) load()
})
</script>

<style scoped>
.browse {
  padding-top: 1.25rem;
}

.crumbs {
  display: flex;
  align-items: center;
  gap: .5rem;
  font-size: 12.5px;
  color: var(--fg-subtle);
}

.crumbs a:hover {
  color: var(--accent);
}

.crumbs__current {
  color: var(--fg-muted);
}

.browse__head {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: .5rem .75rem;
  margin: 1rem 0 1.25rem;
}

.browse__eyebrow {
  flex-basis: 100%;
}

.browse__sub {
  font-size: 14px;
  color: var(--fg-subtle);
}

/* 排序栏 */
.sortbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  min-height: 52px;
  margin-bottom: 1.25rem;
  padding: .25rem .5rem;
  border: 1px solid var(--line-strong);
  border-radius: var(--r-lg);
  background: var(--bg-elevated);
  background: color-mix(in srgb, var(--bg-elevated) 78%, transparent);
  -webkit-backdrop-filter: blur(16px) saturate(140%);
  backdrop-filter: blur(16px) saturate(140%);
  box-shadow: var(--shadow-md);
}

.sortbar__tabs {
  display: flex;
  align-items: center;
  gap: .15rem;
  min-width: 0;
  overflow-x: auto;
  scrollbar-width: none;
}

.sortbar__tabs::-webkit-scrollbar {
  display: none;
}

.sortbar__right {
  display: flex;
  align-items: center;
  gap: .75rem;
  flex: 0 0 auto;
}

.sortbar__total {
  font-size: 12.5px;
  color: var(--fg-subtle);
  white-space: nowrap;
}

.view-toggle {
  display: inline-flex;
  gap: 2px;
}

.view-toggle button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  color: var(--fg-subtle);
  transition: all .2s var(--ease);
}

.view-toggle button:hover {
  color: var(--fg);
}

/* 排序栏 chip: 保持胶囊外观与触控高度 */
.sortbar .chip {
  min-height: 44px;
  height: auto;
  padding: .5rem .75rem;
  font-size: 13px;
  line-height: 1.4;
  color: var(--fg-muted);
  border-radius: var(--r-lg);
  flex-shrink: 0;
}

.sortbar__tabs .chip {
  justify-content: center;
}

.view-toggle button {
  border-radius: var(--r-lg);
}

.sortbar__tabs .chip.is-active,
.view-toggle button.is-active {
  color: var(--accent-strong);
  background: color-mix(in srgb, var(--surface-2) 45%, transparent);
  font-weight: 600;
}

/* 左侧筛选: 选项等宽成列, 文字左对齐, 选中项用浅金底色 */
.filters__chips .chip {
  display: block;
  width: 100%;
  min-width: 0;
  height: 30px;
  padding: 0 .5rem;
  overflow: hidden;
  font-size: 13px;
  font-weight: 500;
  line-height: 30px;
  color: var(--fg-subtle);
  text-align: left;
  text-overflow: ellipsis;
  white-space: nowrap;
  border-radius: var(--r-xs);
}

.filters__chips .chip:hover {
  color: var(--fg);
  background: var(--surface);
}

.filters__chips .chip.is-active {
  color: var(--accent-strong);
  font-weight: 600;
  background: color-mix(in srgb, var(--glow) 20%, var(--surface));
}

.browse button:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}

/* 左右结构: 左侧筛选加宽, 右侧海报网格随之收窄 */
.browse__body {
  display: grid;
  grid-template-columns: 288px minmax(0, 1fr);
  gap: 2.25rem;
  align-items: start;
}

.filters {
  position: sticky;
  top: calc(var(--header-h) + .5rem);
  max-height: calc(100vh - var(--header-h) - 1.5rem);
  overflow-y: auto;
  padding-right: .25rem;
  scrollbar-width: thin;
}

.filters__toggle {
  display: none;
}

/* 标签独占一列, 各分组的标签列宽度一致, 选项按列对齐 */
.filters__group {
  display: grid;
  grid-template-columns: 2.75rem minmax(0, 1fr);
  align-items: start;
  gap: .3rem .75rem;
}

.filters__group + .filters__group {
  margin-top: 1.1rem;
  padding-top: 1.1rem;
  border-top: 1px solid var(--line);
}

.filters__label {
  padding-top: .35rem;
  font-size: 12.5px;
  font-weight: 600;
  letter-spacing: .06em;
  color: var(--fg-muted);
  white-space: nowrap;
}

.filters__chips {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(74px, 1fr));
  gap: .1rem .15rem;
}

.grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 1.4rem .9rem;
}

/* 列表模式 */
.rows {
  display: flex;
  flex-direction: column;
  gap: .25rem;
}

.row {
  display: flex;
  align-items: center;
  gap: 1rem;
  padding: .75rem;
  border-radius: var(--r-lg);
  transition: background-color .2s var(--ease);
}

.row:hover {
  background: var(--surface);
}

.row__poster {
  flex: 0 0 auto;
  width: 72px;
  aspect-ratio: 2 / 3;
  overflow: hidden;
  border-radius: var(--r-sm);
  background: var(--surface-2);
}

.row__poster img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.row__body {
  display: flex;
  flex-direction: column;
  gap: .25rem;
  flex: 1 1 auto;
  min-width: 0;
}

.row__title {
  font-family: var(--font-sans);
  font-size: 16px;
  font-weight: 600;
  color: var(--fg);
}

.row__meta {
  font-size: 12.5px;
  color: var(--fg-subtle);
}

.row__desc {
  font-size: 12.5px;
  line-height: 1.6;
  color: var(--fg-faint);
}

.row__state {
  flex: 0 0 auto;
  font-size: 12px;
  color: var(--fg-subtle);
}

@media (max-width: 1280px) {
  .grid {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}

@media (max-width: 1023px) {
  .browse__body {
    grid-template-columns: 1fr;
    gap: 1rem;
  }

  .filters {
    position: static;
    max-height: none;
    padding-right: 0;
  }

  /* 收起状态下筛选平铺, 标签列与选项列一并放宽 */
  .filters__group {
    grid-template-columns: 3.25rem minmax(0, 1fr);
    gap: .5rem .75rem;
  }

  .filters__group + .filters__group {
    margin-top: .9rem;
    padding-top: .9rem;
  }

  .filters__chips {
    grid-template-columns: repeat(auto-fill, minmax(80px, 1fr));
    gap: .25rem;
  }

  .filters__chips .chip {
    height: 36px;
    padding-inline: .6rem;
    font-size: 13.5px;
    line-height: 36px;
  }

  .filters__toggle {
    display: inline-flex;
    align-items: center;
    gap: .4rem;
    min-height: 44px;
    padding: .5rem 1rem;
    font-size: 14px;
    color: var(--fg-muted);
    border-radius: var(--r-full);
    box-shadow: inset 0 0 0 1px var(--line-strong);
  }

  .filters__toggle svg {
    transition: transform .2s var(--ease);
  }

  .filters__toggle svg.is-open {
    transform: rotate(180deg);
  }

  .filters__badge {
    min-width: 18px;
    height: 18px;
    padding: 0 5px;
    font-size: 11px;
    line-height: 18px;
    text-align: center;
    color: var(--accent-ink);
    border-radius: var(--r-full);
    background: var(--accent);
  }

  .filters__groups {
    display: none;
    margin-top: 1rem;
  }

  .filters__groups.is-open {
    display: block;
  }

  .grid {
    grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  }
}

@media (max-width: 640px) {
  .browse {
    padding-top: .75rem;
  }

  .browse__head {
    margin: .75rem 0;
  }

  .sortbar {
    flex-wrap: wrap;
    gap: .25rem;
    margin-bottom: .75rem;
  }

  .sortbar__tabs {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    width: 100%;
    overflow: visible;
  }

  .sortbar__tabs .chip {
    padding-inline: .25rem;
  }

  .sortbar__right {
    width: 100%;
    justify-content: space-between;
  }

  .filters__groups {
    margin-top: .75rem;
  }

  .grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 1.25rem .75rem;
  }

  .row {
    flex-wrap: wrap;
    gap: .5rem .75rem;
    padding: .5rem 0;
  }

  .row__state {
    margin-left: 84px;
    max-width: calc(100% - 84px);
    overflow-wrap: anywhere;
  }
}

@media (max-width: 480px) {
  .grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
