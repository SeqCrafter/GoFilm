<template>
  <div class="home">
    <HeroBanner v-if="data.banners.length" :banners="data.banners"/>
    <!-- 没有海报时为固定顶栏让出位置 -->
    <div v-else class="home__spacer"/>

    <section v-if="!data.loaded" class="shell home__loading" aria-busy="true" aria-label="正在加载影片">
      <span class="home__loading-title"/>
      <div class="home__skeletons"><div v-for="i in 6" :key="i" class="home__skeleton"/></div>
    </section>
    <section v-else-if="data.error" class="shell section">
      <EmptyState :text="data.error"><button class="btn btn-primary" type="button" @click="loadIndex">重新加载</button></EmptyState>
    </section>
    <template v-else>
      <div class="shell home__notice">
        <Marquee :text="noticeText"/>
      </div>

      <!-- 正在热播 -->
      <section class="shell section home__first-section">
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
        <SectionHeader title="热度排行" eyebrow="Charts">
          <template #chips>
            <div class="segmented" role="group" aria-label="榜单时间范围">
              <button
                  v-for="p in periods"
                  :key="p.value"
                  type="button"
                  class="segmented__btn"
                  :class="{ 'is-active': data.period === p.value }"
                  :aria-pressed="data.period === p.value"
                  @click="changePeriod(p.value)"
              >{{ p.label }}</button>
            </div>
          </template>
        </SectionHeader>
        <div v-if="data.rank.length" class="rank-grid">
          <RankCard
              v-for="(m, i) in data.rank"
              :key="m.mid ?? m.id ?? i"
              :item="m"
              :index="i + 1"
              :hits="hitsOf(i)"
          />
        </div>
        <EmptyState v-else text="暂无榜单数据"/>
      </section>

      <!-- 专题合集 -->
      <section class="shell section" v-if="data.topics.length">
        <SectionHeader title="专题合集" eyebrow="Collections" to="/topic"/>
        <div class="bento" :class="{ 'bento--featured': data.topics.length >= 4 }">
          <RouterLink
              v-for="t in data.topics.slice(0, 4)"
              :key="t.id"
              class="bento__tile"
              :to="`/topic/${t.id}`"
          >
            <img v-if="t.cover" :src="t.cover" alt="" loading="lazy"/>
            <span class="bento__mask"/>
            <span class="bento__label serif">{{ t.name }}</span>
            <span class="bento__enter" aria-hidden="true">↗</span>
          </RouterLink>
        </div>
      </section>

      <!-- 按一级分类的影片栏 -->
      <section v-for="block in data.content" :key="block.nav.id" class="shell section">
        <SectionHeader
            v-if="block.nav.show"
            :title="block.nav.name"
            :eyebrow="categoryLabels[block.nav.name.trim()]"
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
import { loadSiteConfig } from '@/utils/siteConfig'
import HeroBanner from '@/components/media/HeroBanner.vue'
import Marquee from '@/components/layout/Marquee.vue'
import SectionHeader from '@/components/media/SectionHeader.vue'
import PosterRail from '@/components/media/PosterRail.vue'
import RankCard from '@/components/media/RankCard.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const categoryLabels: Record<string, string> = {
  电影: 'Movies',
  电影片: 'Movies',
  电视剧: 'TV Series',
  连续剧: 'TV Series',
  剧集: 'TV Series',
  综艺: 'Variety',
  综艺片: 'Variety',
  动漫: 'Anime',
  动漫片: 'Anime',
  短剧: 'Short Drama'
}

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

const site = reactive({ notice: '' })
const noticeText = computed(() => {
  return site.notice.trim() || '如遇卡顿请尝试刷新 · 本站资源均收集于互联网，仅供学习交流'
})

const hitsOf = (i: number) => Number(data.rank[i]?.hits ?? 0)

const loadRank = () => {
  const period = data.period
  ApiGet('/rank/top', { period, limit: 10 }).then((resp: any) => {
    if (period === data.period && resp?.code === 0) data.rank = resp.data?.list || []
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
    // 周榜与热播共用同一批影片，按字符串 ID 匹配，兼容旧首页缓存。
    const rank = d.rank || []
    const weekly = rank.map((row: any) => data.trending.find(m => m.id === row.mid))
    if (weekly.every(Boolean)) data.rank = weekly
    else loadRank()
  } catch {
    data.error = '暂时无法加载影片，请稍后重试'
  } finally {
    data.loaded = true
  }
}

onMounted(() => {
  loadSiteConfig().then(config => { site.notice = config.notice || '' })
  loadIndex()
})
</script>

<style scoped>
.home__first-section { margin-top: clamp(18px, 2.4vw, 30px); }
.home__spacer { height: calc(var(--header-h) + 12px); }
.home__loading { padding-top: 32px; }
.home__loading-title { display: block; width: 120px; height: 24px; background: var(--surface-2); border-radius: 4px; margin-bottom: 20px; }
.home__skeletons { display: grid; grid-template-columns: repeat(6, minmax(0, 1fr)); gap: 16px; }
.home__skeleton { aspect-ratio: 2 / 3; border-radius: var(--r-md); background: var(--surface-2); }
@media (max-width: 640px) {
  .home__skeletons { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; }
  .home__skeleton:nth-child(n+4) { display: none; }
}

/* 榜单 */
.rank-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  column-gap: clamp(16px, 3vw, 40px);
}

/* 专题合集 */
.bento {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 16rem), 1fr));
  gap: 12px;
}

.bento--featured {
  grid-template-columns: minmax(0, 1.5fr) repeat(3, minmax(0, 1fr));
}

.bento__tile {
  position: relative;
  display: flex;
  align-items: end;
  justify-content: space-between;
  gap: 12px;
  min-width: 0;
  min-height: 150px;
  padding: 16px;
  overflow: hidden;
  isolation: isolate;
  border-radius: var(--r-sm);
  background: #302721;
  color: #fff;
}

.bento__tile img,
.bento__mask {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  z-index: -1;
}

.bento__tile img {
  object-fit: cover;
  transition: transform .45s var(--ease);
}

.bento__mask {
  background: linear-gradient(to top, rgb(0 0 0 / .86), rgb(0 0 0 / .14) 74%);
}

.bento__tile:hover img {
  transform: scale(1.04);
}

.bento__label {
  font-size: clamp(1rem, 1.8vw, 1.4rem);
  font-weight: 600;
  color: #fff;
  overflow-wrap: anywhere;
}

.bento__enter {
  color: #fff;
  flex: 0 0 auto;
}

@media (max-width: 850px) {
  .rank-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .bento--featured {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

}

@media (max-width: 540px) {
  .rank-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
