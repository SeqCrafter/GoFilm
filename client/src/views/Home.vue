<template>
  <div class="home">
    <HeroBanner v-if="data.banners.length" :banners="data.banners"/>
    <!-- 没有海报时为固定顶栏让出位置 -->
    <div v-else class="home__spacer"/>
    <div class="shell">
      <Marquee :text="noticeText"/>
    </div>

    <section v-if="!data.loaded" class="shell home__loading" aria-busy="true" aria-label="正在加载影片">
      <span class="home__loading-title"/>
      <div class="home__skeletons"><div v-for="i in 6" :key="i" class="home__skeleton"/></div>
    </section>
    <section v-else-if="data.error" class="shell section">
      <EmptyState :text="data.error"><button class="btn btn-primary" type="button" @click="loadIndex">重新加载</button></EmptyState>
    </section>
    <template v-else>
    <!-- 正在热播 -->
    <section class="shell section">
      <SectionHeader title="正在热播" eyebrow="Trending" to="/rank"/>
      <PosterRail v-if="data.trending.length" :list="data.trending"/>
      <EmptyState v-else text="暂无热播影片, 请先在管理后台完成采集"/>
    </section>

    <!-- 最新上架 -->
    <section class="shell section">
      <SectionHeader title="最新上架" eyebrow="New Arrivals" to="/vod/type/1"/>
      <PosterRail v-if="data.newArrivals.length" :list="data.newArrivals"/>
      <EmptyState v-else text="暂无最新上架影片"/>
    </section>

    <!-- 热度排行 -->
    <section class="shell section">
      <SectionHeader title="热度排行" eyebrow="Top 10">
        <template #chips>
          <div class="segmented">
            <button
                v-for="p in periods"
                :key="p.value"
                type="button"
                class="segmented__btn"
                :class="{ 'is-active': data.period === p.value }"
                @click="changePeriod(p.value)"
            >{{ p.label }}</button>
          </div>
        </template>
      </SectionHeader>
      <div v-if="data.rank.length" class="rank-grid">
        <RankCard
            v-for="(m, i) in data.rank"
            :key="m.id ?? i"
            :item="m"
            :index="i + 1"
            :hits="hitsOf(i)"
            :hero="i < 5"
        />
      </div>
      <EmptyState v-else text="暂无榜单数据"/>
    </section>

    <!-- 专题合集 -->
    <section class="shell section" v-if="data.topics.length">
      <SectionHeader title="专题合集" eyebrow="Collections" to="/topic"/>
      <div class="bento">
        <RouterLink
            v-for="(t, i) in data.topics.slice(0, 4)"
            :key="t.id"
            class="bento__tile"
            :class="{ 'bento__tile--lg': i === 0 }"
            :to="`/topic/${t.id}`"
        >
          <img v-if="t.cover" :src="t.cover" :alt="t.name" loading="lazy"/>
          <span class="bento__mask"/>
          <span class="bento__label serif">{{ t.name }}</span>
          <span class="bento__enter">进入专题</span>
        </RouterLink>
      </div>
    </section>

    <!-- 按一级分类的影片栏 -->
    <section v-for="block in data.content" :key="block.nav.id" class="shell section">
      <SectionHeader
          v-if="block.nav.show"
          :title="block.nav.name"
          :eyebrow="eyebrowOf(block.nav.name)"
          :to="`/vod/type/${block.nav.id}`"
      >
        <template #chips>
          <RouterLink
              v-for="c in (block.nav.children || []).slice(0, 6)"
              :key="c.id"
              class="chip"
              :to="{ path: `/vod/type/${block.nav.id}`, query: { Category: String(c.id) } }"
          >{{ c.name }}
          </RouterLink>
        </template>
      </SectionHeader>
      <PosterRail v-if="block.movies && block.movies.length" :list="block.movies"/>
      <EmptyState v-else text="该分类暂无影片"/>
    </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive } from 'vue'
import { ApiGet } from '@/utils/request'
import HeroBanner from '@/components/media/HeroBanner.vue'
import Marquee from '@/components/layout/Marquee.vue'
import SectionHeader from '@/components/media/SectionHeader.vue'
import PosterRail from '@/components/media/PosterRail.vue'
import RankCard from '@/components/media/RankCard.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const data = reactive({
  banners: [] as any[],
  content: [] as any[],
  trending: [] as any[],
  newArrivals: [] as any[],
  rank: [] as any[],
  topics: [] as any[],
  period: 'week',
  loaded: false,
  error: ''
})

const periods = [
  { label: '本周', value: 'week' },
  { label: '本月', value: 'month' }
]

// 跑马灯公告读取站点配置: 欢迎语跟随站点名称, 公告内容在后台「站点配置 → 首页公告」维护
const site = reactive({ siteName: '', notice: '' })
const noticeText = computed(() => {
  return site.notice.trim() || '如遇卡顿请尝试刷新 · 本站资源均收集于互联网，仅供学习交流'
})

const eyebrowOf = (name: string) => {
  if (!name) return ''
  if (name.includes('电影')) return 'Movie'
  if (name.includes('剧')) return 'TV'
  if (name.includes('综艺')) return 'Variety'
  if (name.includes('动漫')) return 'Anime'
  return 'Drama'
}

const hitsOf = (i: number) => Number(data.rank[i]?.hits ?? 0)

const loadRank = () => {
  ApiGet('/rank/top', { period: data.period, limit: 10 }).then((resp: any) => {
    if (resp?.code === 0) data.rank = resp.data?.list || []
  })
}

const changePeriod = (p: string) => {
  if (data.period === p) return
  data.period = p
  loadRank()
}

const loadIndex = async () => {
  data.loaded = false
  data.error = ''
  try {
    const resp: any = await ApiGet('/index')
    if (resp?.code !== 0) throw new Error('首页数据加载失败')
    const d = resp.data || {}
    data.banners = d.banners || []
    data.content = d.content || []
    data.trending = d.trending || []
    data.newArrivals = d.newArrivals || []
    data.topics = d.topics || []
    data.rank = d.rank || []
  } catch {
    data.error = '暂时无法加载影片，请稍后重试'
  } finally {
    data.loaded = true
  }
}

onMounted(() => {
  ApiGet('/config/basic').then((resp: any) => {
    if (resp?.code === 0) {
      site.siteName = resp.data?.siteName || ''
      site.notice = resp.data?.notice || ''
    }
  }).catch(() => undefined)
  loadIndex()
})
</script>

<style scoped>
.home > div.shell + .section { margin-top: 24px; }
.home__spacer { height: 88px; }
.home__loading { padding-top: 32px; }
.home__loading-title { display: block; width: 120px; height: 24px; background: var(--surface-2); border-radius: 4px; margin-bottom: 20px; }
.home__skeletons { display: grid; grid-template-columns: repeat(6, minmax(0, 1fr)); gap: 16px; }
.home__skeleton { aspect-ratio: 2 / 3; border-radius: var(--r-md); background: var(--surface-2); }
@media (max-width: 640px) {
  .home__spacer { height: 76px; }
  .home__skeletons { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; }
  .home__skeleton:nth-child(n+4) { display: none; }
}

/* 分段切换 */
.segmented {
  display: inline-flex;
  align-items: center;
  gap: .15rem;
  height: 36px;
  padding: 3px;
  border-radius: var(--r-full);
  background: var(--surface);
}

.segmented__btn {
  height: 30px;
  padding: 0 .9rem;
  font-size: 13px;
  color: var(--fg-subtle);
  border-radius: var(--r-full);
  transition: all .2s var(--ease);
}

.segmented__btn.is-active {
  color: var(--fg);
  background: var(--bg-elevated);
  box-shadow: var(--shadow-sm);
}

/* 榜单 */
.rank-grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 1rem;
  overflow: hidden;
}

/* 专题 bento */
.bento {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  grid-auto-rows: 145px;
  gap: 1rem;
}

.bento__tile {
  position: relative;
  overflow: hidden;
  border-radius: var(--r-xl);
  background: var(--surface-3);
  border: 1px solid var(--line);
  transition: transform .3s var(--ease), border-color .3s var(--ease);
}

.bento__tile--lg {
  grid-column: span 2;
  grid-row: span 2;
}

.bento__tile:hover {
  transform: translateY(-3px);
  border-color: rgb(var(--glow-rgb) / .6);
}

.bento__tile img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform .6s var(--ease);
}

.bento__tile:hover img {
  transform: scale(1.04);
}

.bento__mask {
  position: absolute;
  inset: 0;
  background: linear-gradient(to top, rgb(0 0 0 / .72) 0%, rgb(0 0 0 / .12) 55%, transparent 100%);
}

.bento__label {
  position: absolute;
  left: 1.1rem;
  bottom: 1rem;
  font-size: 20px;
  font-weight: 600;
  color: #fff;
}

.bento__tile--lg .bento__label {
  font-size: 26px;
}

.bento__enter {
  position: absolute;
  right: 1rem;
  bottom: 1.1rem;
  padding: .3rem .8rem;
  font-size: 12px;
  color: #fff;
  border-radius: var(--r-full);
  background: rgb(255 255 255 / .18);
  backdrop-filter: blur(6px);
  opacity: 0;
  transform: translateY(6px);
  transition: all .25s var(--ease);
}

.bento__tile:hover .bento__enter {
  opacity: 1;
  transform: translateY(0);
}

@media (max-width: 1100px) {
  .rank-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 900px) {
  .bento {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    grid-auto-rows: 120px;
  }

  .rank-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 1rem;
  }
}
</style>
