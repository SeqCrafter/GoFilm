<template>
  <div class="rank-card" :class="{ 'rank-card--hero': hero }" @click="go">
    <span class="rank-card__num" aria-hidden="true">{{ index }}</span>
    <div class="rank-card__poster">
      <img v-if="!failed" :src="item.picture" :alt="item.name" loading="lazy" @error="failed = true"/>
      <div v-else class="rank-card__fallback">{{ (item.name || '?').slice(0, 1) }}</div>
    </div>
    <div class="rank-card__body">
      <h3 class="rank-card__title line-2">{{ item.name }}</h3>
      <p class="rank-card__meta">{{ hits }} 热度</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'

const props = withDefaults(defineProps<{
  item: Record<string, any>
  index?: number
  hits?: number
  hero?: boolean
}>(), {
  index: 1,
  hits: 0,
  hero: false
})

const router = useRouter()
const failed = ref(false)

const hits = computed(() => props.hits || Number(props.item?.hits ?? 0))

const go = () => {
  const id = props.item?.id
  if (!id) return
  router.push({ path: '/vod/detail', query: { id: String(id) } })
}
</script>

<style scoped>
.rank-card {
  position: relative;
  padding-left: 46px;
  cursor: pointer;
  transition: transform .26s var(--ease);
}

.rank-card:hover {
  transform: translateY(-4px);
}

.rank-card__num {
  position: absolute;
  left: -8px;
  bottom: 22px;
  font-family: var(--font-display);
  font-size: 120px;
  line-height: 1;
  font-weight: 600;
  color: var(--surface-3);
  opacity: .85;
  user-select: none;
  pointer-events: none;
  z-index: 0;
}

.rank-card--hero .rank-card__num {
  font-size: 150px;
  bottom: 26px;
  left: -12px;
}

.rank-card__poster {
  position: relative;
  z-index: 1;
  width: 100%;
  aspect-ratio: 2 / 3;
  border-radius: var(--r-md);
  overflow: hidden;
  background: var(--surface-2);
  border: 1px solid var(--line);
  transition: border-color .26s var(--ease), box-shadow .26s var(--ease);
}

.rank-card:hover .rank-card__poster {
  border-color: rgb(var(--glow-rgb) / .55);
  box-shadow: 0 18px 36px -22px rgb(var(--shadow-color) / .8);
}

.rank-card__poster img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform .5s var(--ease);
}

.rank-card:hover .rank-card__poster img {
  transform: scale(1.04);
}

.rank-card__fallback {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  font-family: var(--font-display);
  font-size: 42px;
  color: var(--fg-faint);
}

.rank-card__body {
  position: relative;
  z-index: 1;
  padding-top: .55rem;
}

.rank-card__title {
  font-size: 15px;
  font-weight: 500;
  line-height: 1.35;
  color: var(--fg);
  transition: color .2s var(--ease);
}

.rank-card:hover .rank-card__title {
  color: var(--accent);
}

.rank-card__meta {
  margin-top: 2px;
  font-size: 13px;
  color: var(--fg-subtle);
}

@media (max-width: 720px) {
  .rank-card {
    padding-left: 26px;
  }

  .rank-card__num {
    font-size: 76px;
    left: -6px;
    bottom: 16px;
  }
}
</style>
