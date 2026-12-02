<template>
  <RouterLink class="poster-card" :to="{ path: '/vod/detail', query: { id: String(item.id) } }">
    <div class="poster-card__media">
      <span v-if="imageStatus !== 'loaded'" class="poster-card__fallback" aria-hidden="true">
        {{ (item.name || '未知').slice(0, 1) }}
      </span>
      <img
          v-if="item.picture && imageStatus !== 'failed'"
          :key="item.picture"
          class="poster-card__img"
          :class="{ 'is-loaded': imageStatus === 'loaded' }"
          :src="item.picture"
          alt=""
          loading="lazy"
          @load="imageStatus = 'loaded'"
          @error="imageStatus = 'failed'"
      />

      <span v-if="score > 0" class="badge badge--score">
        <svg viewBox="0 0 24 24" width="11" height="11" aria-hidden="true">
          <path fill="currentColor"
                d="M12 2.5l2.9 5.9 6.6.9-4.8 4.6 1.2 6.5-5.9-3.1-5.9 3.1 1.2-6.5L2.5 9.3l6.6-.9z"/>
        </svg>
        {{ score.toFixed(1) }}
      </span>

      <span v-if="remarkText" class="badge badge--state">{{ remarkText }}</span>
    </div>

    <h3 class="poster-card__title line-1">{{ item.name }}</h3>
    <p class="poster-card__meta line-1">{{ metaText }}</p>
  </RouterLink>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'

const props = defineProps<{
  item: Record<string, any>
  width?: string
  // 元信息是否附带分类名(片库页: 年份 · 地区 · 分类)
  showClass?: boolean
}>()

const imageStatus = ref<'pending' | 'loaded' | 'failed'>('pending')
watch(() => props.item.picture, () => { imageStatus.value = 'pending' })

const score = computed(() => {
  const s = Number(props.item?.score ?? 0)
  return Number.isFinite(s) ? s : 0
})

// 状态角标: 优先展示更新状态, 过长时压缩为集数
const remarkText = computed(() => {
  const r = String(props.item?.remarks ?? '').trim()
  if (!r) return ''
  if (r.length <= 10) return r
  const m = r.match(/(\d+)\s*(集|期)/)
  if (m) return `${m[1]}${m[2]}`
  return r.slice(0, 8) + '…'
})

const metaText = computed(() => {
  const year = String(props.item?.year ?? '').slice(0, 4)
  const area = String(props.item?.area ?? '').split(',')[0]
  const parts = [year || '未知', area || '未知']
  if (props.showClass && props.item?.cName) parts.push(String(props.item.cName))
  return parts.join(' · ')
})

</script>

<style scoped>
.poster-card {
  display: block;
  width: 100%;
  cursor: pointer;
  transition: transform .26s var(--ease);
}

.poster-card:hover {
  transform: translateY(-4px);
}

.poster-card__media {
  position: relative;
  width: 100%;
  aspect-ratio: 2 / 3;
  border-radius: var(--r-sm);
  overflow: hidden;
  background: var(--surface-2);
  box-shadow: inset 0 0 0 1px rgb(var(--shadow-color) / .08);
  transition: box-shadow .26s var(--ease);
}

.poster-card:hover .poster-card__media,
.poster-card:focus-visible .poster-card__media {
  box-shadow: inset 0 0 0 1px rgb(var(--glow-rgb) / .45), 0 18px 36px -22px rgb(var(--shadow-color) / .8);
}

.poster-card__img {
  position: absolute;
  inset: 0;
  visibility: hidden;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform .5s var(--ease);
}

.poster-card__img.is-loaded {
  visibility: visible;
}

.poster-card:hover .poster-card__img {
  transform: scale(1.05);
}

.poster-card__fallback {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  font-family: var(--font-display);
  font-size: 42px;
  color: var(--fg-subtle);
  background: var(--surface-2);
}

.badge {
  position: absolute;
  display: inline-flex;
  align-items: center;
  gap: .2rem;
  padding: 2px 7px;
  font-size: 12px;
  line-height: 1.5;
  font-weight: 500;
  color: #fff;
  border-radius: var(--r-xs);
  background: rgb(0 0 0 / .55);
  backdrop-filter: blur(6px);
}

.badge--score {
  top: 8px;
  right: 8px;
  color: #FFE7B4;
  border-radius: var(--r-full);
}

.badge--state {
  bottom: 8px;
  left: 8px;
  display: block;
  font-size: 12px;
  font-weight: 500;
  background: rgb(20 17 15 / .88);
  backdrop-filter: none;
  max-width: calc(100% - 16px);
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.poster-card__title {
  margin-top: .65rem;
  padding-inline: 2px;
  font-size: 14.5px;
  font-weight: 600;
  color: var(--fg);
  transition: color .2s var(--ease);
}

.poster-card:hover .poster-card__title {
  color: var(--accent);
}

.poster-card__meta {
  margin-top: 2px;
  padding-inline: 2px;
  font-size: 12px;
  color: var(--fg-subtle);
}
</style>
