<template>
  <div class="search">
    <div class="shell search__inner">
      <form class="search__bar" @submit.prevent="submit">
        <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
          <path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"
                d="M11 4a7 7 0 100 14 7 7 0 000-14zM17 17l3.5 3.5"/>
        </svg>
        <input v-model="keyword" class="search__input" type="search" placeholder="输入关键字搜索 影片, 剧集, 综艺"/>
        <button class="btn btn-primary btn-sm" type="submit">搜索</button>
      </form>

      <div v-if="resultKeyword" class="search__head">
        <h1 class="display-md">“{{ resultKeyword }}” 的搜索结果</h1>
        <p v-if="page.total" class="search__count">共 <b>{{ page.total }}</b> 部相关作品</p>
      </div>

      <div v-if="list.length" class="search__list">
        <RouterLink
            v-for="m in list"
            :key="m.id"
            class="row"
            :to="{ path: '/vod/detail', query: { id: String(m.id) } }"
        >
          <div class="row__poster">
            <img v-if="m.picture" :src="m.picture" :alt="m.name" loading="lazy" @error="onImgError"/>
            <div v-else class="row__fallback">{{ (m.name || '?').slice(0, 1) }}</div>
          </div>
          <div class="row__body">
            <h2 class="row__title">{{ m.name }}</h2>
            <div class="row__tags">
              <span v-if="m.cName" class="row__tag">{{ m.cName }}</span>
              <span v-if="m.year" class="row__tag">{{ String(m.year).slice(0, 4) }}</span>
              <span v-if="m.area" class="row__tag">{{ m.area }}</span>
              <span v-if="m.remarks" class="row__tag row__tag--accent">{{ m.remarks }}</span>
            </div>
            <p class="row__meta"><em>导演</em>{{ m.director || '未知' }}</p>
            <p class="row__meta"><em>主演</em>{{ m.actor || '未知' }}</p>
            <p class="row__desc line-2"><em>剧情</em>{{ plainBlurb(m) }}</p>
          </div>
        </RouterLink>
      </div>
      <EmptyState v-else-if="resultKeyword" :text="`未找到与“${resultKeyword}”相关的影片`"/>
      <EmptyState v-else text="输入关键字开始搜索"/>

      <Pagination :current="page.current" :page-count="page.pageCount" @change="goPage"/>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ApiGet } from '@/utils/request'
import Pagination from '@/components/common/Pagination.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const route = useRoute()
const router = useRouter()

const keyword = ref('')
const resultKeyword = ref('')
const list = ref<any[]>([])
const page = reactive({ current: 1, pageCount: 0, total: 0 })

const plainBlurb = (m: any) => {
  const text = String(m?.blurb ?? '').replace(/<[^>]*>/g, '').trim()
  return text || '暂无简介'
}

const onImgError = (e: Event) => {
  ;(e.target as HTMLImageElement).style.opacity = '0'
}

const goPage = (p: number) => {
  router.push({ path: '/search', query: { search: resultKeyword.value, current: String(p) } })
}

const submit = () => {
  const kw = keyword.value.trim()
  if (!kw) return
  router.push({ path: '/search', query: { search: kw, current: '1' } })
}

const load = () => {
  const kw = String(route.query.search ?? '')
  keyword.value = kw
  resultKeyword.value = kw
  if (!kw) {
    list.value = []
    return
  }
  ApiGet('/searchFilm', { keyword: kw, current: route.query.current ?? 1 }).then((resp: any) => {
    if (resp?.code !== 0) {
      list.value = []
      page.total = 0
      page.pageCount = 0
      return
    }
    const data = resp.data || {}
    list.value = data.list || []
    page.current = Number(data.page?.current ?? 1)
    page.pageCount = Number(data.page?.pageCount ?? 0)
    page.total = Number(data.page?.total ?? 0)
  })
}

onMounted(load)
watch(() => route.fullPath, load)
</script>

<style scoped>
.search {
  padding-top: 2rem;
}

.search__bar {
  display: flex;
  align-items: center;
  gap: .75rem;
  height: 56px;
  padding: 0 .5rem 0 1.25rem;
  border-radius: var(--r-full);
  background: var(--bg-elevated);
  border: 1px solid var(--line);
  color: var(--fg-faint);
  box-shadow: var(--shadow-sm);
}

.search__input {
  flex: 1 1 auto;
  min-width: 0;
  border: none;
  outline: none;
  background: transparent;
  font-size: 15px;
  color: var(--fg);
}

.search__head {
  margin-top: 2rem;
}

.search__count {
  margin-top: .35rem;
  font-size: 13px;
  color: var(--fg-subtle);
}

.search__count b {
  color: var(--accent);
}

.search__list {
  display: flex;
  flex-direction: column;
  gap: .85rem;
  margin-top: 1.5rem;
}

.row {
  display: flex;
  gap: 1.15rem;
  padding: .85rem;
  border-radius: var(--r-lg);
  background: var(--bg-elevated);
  border: 1px solid var(--line);
  transition: border-color .2s var(--ease), transform .2s var(--ease);
}

.row:hover {
  border-color: rgb(var(--glow-rgb) / .55);
  transform: translateY(-2px);
}

.row__poster {
  flex: 0 0 96px;
  aspect-ratio: 3 / 4;
  border-radius: var(--r-sm);
  overflow: hidden;
  background: var(--surface-2);
}

.row__poster img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.row__fallback {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  font-family: var(--font-display);
  font-size: 28px;
  color: var(--fg-faint);
}

.row__body {
  min-width: 0;
  flex: 1 1 auto;
}

.row__title {
  font-family: var(--font-display);
  font-size: 17px;
  font-weight: 600;
  color: var(--fg);
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.row__tags {
  display: flex;
  flex-wrap: wrap;
  gap: .35rem;
  margin: .4rem 0 .5rem;
}

.row__tag {
  padding: 1px .55rem;
  font-size: 12px;
  color: var(--fg-subtle);
  border-radius: var(--r-full);
  background: var(--surface-2);
}

.row__tag--accent {
  color: var(--accent);
  background: rgb(var(--glow-rgb) / .12);
}

.row__meta,
.row__desc {
  font-size: 13px;
  line-height: 1.6;
  color: var(--fg-subtle);
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.row__desc {
  white-space: normal;
}

.row__meta em,
.row__desc em {
  font-style: normal;
  margin-right: .4rem;
  color: var(--fg-faint);
}

@media (max-width: 720px) {
  .row__poster {
    flex: 0 0 72px;
  }

  .row__desc {
    display: none;
  }
}
</style>
