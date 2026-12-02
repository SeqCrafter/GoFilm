<template>
  <div class="search">
    <div class="shell search__inner">
      <form class="search__bar" @submit.prevent="submit">
        <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
          <path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"
                d="M11 4a7 7 0 100 14 7 7 0 000-14zM17 17l3.5 3.5"/>
        </svg>
        <input v-model="keyword" class="search__input" type="search" aria-label="搜索影片、剧集或综艺" placeholder="搜索影片、剧集、综艺"/>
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
  padding-top: 1.25rem;
}

.search__bar {
  display: flex;
  align-items: center;
  gap: .75rem;
  height: 56px;
  padding: 0 .5rem 0 1.25rem;
  border-radius: var(--r-md);
  background: var(--bg-elevated);
  border: 1px solid var(--line-strong);
  color: var(--fg-subtle);
}

.search__bar:focus-within {
  border-color: var(--accent);
}

.search__bar > svg {
  flex-shrink: 0;
}

.search__bar .btn {
  min-height: 44px;
  min-width: 64px;
  flex-shrink: 0;
  font-size: 14px;
}

.search__input {
  flex: 1 1 auto;
  min-width: 0;
  border: none;
  outline: none;
  background: transparent;
  font-size: 16px;
  color: var(--fg);
}

.search__head {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: .5rem 1rem;
  margin-top: 1.25rem;
}

.search__head h1 {
  min-width: 0;
  overflow-wrap: anywhere;
  line-height: 1.4;
}

.search__count {
  margin: 0;
  font-size: 13px;
  color: var(--fg-subtle);
}

.search__count b {
  color: var(--accent);
}

.search__list {
  display: flex;
  flex-direction: column;
  gap: 0;
  margin-top: .75rem;
}

.row {
  display: flex;
  align-items: flex-start;
  gap: 1rem;
  padding: 1rem 0;
  transition: background-color .2s var(--ease);
}

.row + .row {
  border-top: 1px solid var(--line);
}

.row:hover {
  background: var(--surface);
}

.row:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 3px;
}

.row__poster {
  flex: 0 0 96px;
  aspect-ratio: 2 / 3;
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
  font-family: var(--font-sans);
  font-size: 17px;
  font-weight: 600;
  line-height: 1.5;
  color: var(--fg);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  overflow-wrap: anywhere;
}

.row__tags {
  display: flex;
  flex-wrap: wrap;
  gap: .35rem;
  margin: .4rem 0 .5rem;
}

.row__tag {
  font-size: 13px;
  line-height: 1.5;
  color: var(--fg-subtle);
  overflow-wrap: anywhere;
}

.row__tag + .row__tag::before {
  content: '·';
  margin-right: .35rem;
  color: var(--fg-subtle);
}

.row__tag--accent {
  color: var(--accent-strong);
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
  .search {
    padding-top: .75rem;
  }

  .search__bar {
    gap: .5rem;
    padding-left: .75rem;
  }

  .search__head {
    margin-top: 1rem;
  }

  .search__list {
    margin-top: .5rem;
  }

  .row {
    gap: .75rem;
    padding-block: .85rem;
  }

  .row__poster {
    flex: 0 0 88px;
  }

  .row__title {
    font-size: 16px;
  }

  .row__desc {
    display: none;
  }
}
</style>
