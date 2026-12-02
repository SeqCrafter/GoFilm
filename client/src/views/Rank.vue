<template>
  <div class="rank">
    <div class="shell rank__inner">
      <header class="rank__head">
        <div class="rank__heading">
          <span class="eyebrow" lang="en">Charts</span>
          <h1 class="display-md">热度排行榜</h1>
        </div>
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
      </header>

      <div v-if="data.list.length" class="rank__grid">
        <RankCard
            v-for="(m, i) in data.list"
            :key="m.id ?? i"
            :item="m"
            :index="(data.page.current - 1) * data.page.pageSize + i + 1"
            :hits="hitsOf(i)"
        />
      </div>
      <EmptyState v-else text="暂无榜单数据"/>

      <Pagination :current="data.page.current" :page-count="data.page.pageCount" @change="goPage"/>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ApiGet } from '@/utils/request'
import RankCard from '@/components/media/RankCard.vue'
import Pagination from '@/components/common/Pagination.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const router = useRouter()

const periods = [
  { label: '本周', value: 'week' },
  { label: '本月', value: 'month' }
]

const data = reactive({
  period: 'week',
  list: [] as any[],
  rank: [] as any[],
  page: { current: 1, pageCount: 0, total: 0, pageSize: 20 }
})

const hitsOf = (i: number) => Number(data.rank[i]?.hits ?? data.list[i]?.hits ?? 0)

const load = () => {
  ApiGet('/rank', { period: data.period, current: data.page.current, pageSize: data.page.pageSize })
      .then((resp: any) => {
        if (resp?.code !== 0) {
          data.list = []
          return
        }
        const d = resp.data || {}
        data.list = d.list || []
        data.rank = d.rank || []
        data.page.current = Number(d.page?.current ?? 1)
        data.page.pageCount = Number(d.page?.pageCount ?? 0)
        data.page.total = Number(d.page?.total ?? 0)
      })
}

const goPage = (p: number) => {
  data.page.current = p
  load()
}

const changePeriod = (p: string) => {
  if (data.period === p) return
  data.period = p
  data.page.current = 1
  load()
}

onMounted(() => {
  const q = new URLSearchParams(window.location.search)
  const p = q.get('period')
  if (p === 'month' || p === 'week') data.period = p
  load()
})
</script>

<style scoped>
.rank {
  padding-top: 1.25rem;
}

.rank__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: .75rem;
  margin-bottom: 1.25rem;
  flex-wrap: wrap;
}

.rank__heading {
  display: grid;
  justify-items: start;
  gap: 5px;
}

.rank__grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  column-gap: clamp(16px, 3vw, 40px);
}

@media (max-width: 850px) {
  .rank__grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 720px) {
  .rank {
    padding-top: .75rem;
  }

  .rank__head {
    margin-bottom: 1rem;
  }
}
@media (max-width: 540px) {
  .rank__grid { grid-template-columns: minmax(0, 1fr); }
}
</style>
