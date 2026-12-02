<template>
  <component :is="location ? RouterLink : 'div'" :to="location" class="rank-card">
    <span class="rank-card__num">{{ index }}</span>
    <div class="rank-card__poster" aria-hidden="true">
      <span v-if="imageStatus !== 'loaded'" class="rank-card__fallback">{{ (item.name || '?').slice(0, 1) }}</span>
      <img
          v-if="item.picture && imageStatus !== 'failed'"
          :key="item.picture"
          :src="item.picture"
          :class="{ 'is-loaded': imageStatus === 'loaded' }"
          alt=""
          :loading="index <= 8 ? 'eager' : 'lazy'"
          @load="imageStatus = 'loaded'"
          @error="imageStatus = 'failed'"
      />
    </div>
    <div class="rank-card__body">
      <h3 class="rank-card__title line-2">{{ item.name }}</h3>
      <p class="rank-card__meta">{{ heat }} 热度</p>
    </div>
  </component>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'

const props = withDefaults(defineProps<{
  item: Record<string, any>
  index?: number
  hits?: number
}>(), {
  index: 1,
  hits: 0
})

const imageStatus = ref<'pending' | 'loaded' | 'failed'>('pending')
watch(() => props.item.picture, () => { imageStatus.value = 'pending' })

const heat = computed(() => {
  const hits = props.hits || Number(props.item.hits ?? 0)
  return Number.isFinite(hits) ? hits.toLocaleString('zh-CN') : '0'
})

const location = computed(() => {
  // 榜单接口返回 mid，片库列表返回 id。
  const id = props.item.mid ?? props.item.id
  return id ? { path: '/vod/detail', query: { id: String(id) } } : undefined
})
</script>

<style scoped>
.rank-card {
  display: grid;
  grid-template-columns: minmax(2.6rem, auto) 48px minmax(0, 1fr);
  align-items: center;
  gap: 12px;
  min-width: 0;
  padding: 10px 8px 10px 0;
  border-bottom: 1px solid var(--line);
  transition: background-color .2s var(--ease), color .2s var(--ease);
}

a.rank-card:hover,
a.rank-card:focus-visible {
  color: var(--accent-strong);
  background: var(--surface);
  border-radius: var(--r-xs);
}

.rank-card__num {
  padding-inline: 4px;
  font: 600 clamp(1.3rem, 2.4vw, 2rem)/1 var(--font-display);
  font-variant-numeric: tabular-nums;
  color: var(--accent);
  text-align: center;
}

.rank-card__poster {
  position: relative;
  aspect-ratio: 2 / 3;
  border-radius: var(--r-xs);
  overflow: hidden;
  background: var(--surface-2);
}

.rank-card__poster img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  visibility: hidden;
}

.rank-card__poster img.is-loaded {
  visibility: visible;
}

.rank-card__fallback {
  display: grid;
  place-items: center;
  height: 100%;
  font-family: var(--font-display);
  color: var(--fg-subtle);
}

.rank-card__title {
  font-size: 15px;
  font-weight: 600;
  line-height: 1.4;
  overflow-wrap: anywhere;
}

.rank-card__meta {
  margin-top: 4px;
  font-size: 13px;
  font-variant-numeric: tabular-nums;
  color: var(--fg-subtle);
}
</style>
