<template>
  <div class="rank">
    <div class="shell rank__inner">
      <header class="rank__head">
        <h1 class="display-md rank__title">热度排行榜</h1>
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
            hero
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

.rank__title {
  margin: 0;
}

.rank__grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 1.5rem 1rem;
}

.segmented {
  display: inline-flex;
  align-items: center;
  gap: .25rem;
  flex-shrink: 0;
}

.segmented__btn {
  min-height: 44px;
  min-width: 64px;
  padding: .5rem 1rem;
  font-family: var(--font-sans);
  font-size: 14px;
  line-height: 1.4;
  color: var(--fg-muted);
  border-radius: var(--r-sm);
  transition: color .2s var(--ease), background-color .2s var(--ease);
}

.segmented__btn:hover {
  color: var(--accent-strong);
  background: var(--surface);
}

.segmented__btn.is-active {
  color: var(--accent-strong);
  background: var(--surface-2);
  font-weight: 600;
}

.segmented__btn:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}

@media (max-width: 1100px) {
  .rank__grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 720px) {
  .rank {
    padding-top: .75rem;
  }

  .rank__head {
    margin-bottom: 1rem;
  }

  .segmented__btn {
    padding-inline: .75rem;
  }

  .rank__grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 1.25rem .75rem;
  }
}
</style>
