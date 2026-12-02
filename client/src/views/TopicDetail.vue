<template>
  <div class="topic-detail">
    <div class="shell topic-detail__inner">
      <RouterLink class="topic-detail__back" to="/topic">← 返回专题列表</RouterLink>

      <header class="topic-detail__head">
        <span class="eyebrow">Collection</span>
        <h1 class="display-md">{{ topic.name || '专题' }}</h1>
        <p v-if="topic.remark" class="topic-detail__remark">{{ topic.remark }}</p>
      </header>

      <div v-if="topic.list && topic.list.length" class="topic-detail__grid">
        <PosterCard v-for="m in topic.list" :key="m.id" :item="m"/>
      </div>
      <EmptyState v-else text="该专题暂无影片"/>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ApiGet } from '@/utils/request'
import { setPageTitle } from '@/utils/pageTitle'
import PosterCard from '@/components/media/PosterCard.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const route = useRoute()
const topic = ref<Record<string, any>>({})

watch(() => route.params.id, (id) => {
  if (!id) return
  topic.value = {}
  ApiGet('/topic/detail', { id }).then((resp: any) => {
    if (route.params.id !== id || resp?.code !== 0) return
    topic.value = resp.data || {}
    if (topic.value.name) setPageTitle(topic.value.name)
  })
}, { immediate: true })
</script>

<style scoped>
.topic-detail {
  padding-top: 2rem;
}

.topic-detail__back {
  display: inline-block;
  margin-bottom: 1.25rem;
  font-size: 13px;
  color: var(--fg-subtle);
}

.topic-detail__back:hover {
  color: var(--accent);
}

.topic-detail__head {
  display: flex;
  flex-direction: column;
  gap: .5rem;
  margin-bottom: 2rem;
}

.topic-detail__remark {
  font-size: 14px;
  color: var(--fg-muted);
  max-width: 46rem;
}

.topic-detail__grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
  gap: 1.5rem 1rem;
}

@media (max-width: 720px) {
  .topic-detail__grid {
    grid-template-columns: repeat(auto-fill, minmax(124px, 1fr));
  }
}
</style>
