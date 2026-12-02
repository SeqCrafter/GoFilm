<template>
  <div class="rail" ref="railEl">
    <div class="rail__track">
      <div
          v-for="(item, i) in list"
          :key="item.id ?? i"
          class="rail__item"
          :style="{ width: itemWidth }"
      >
        <PosterCard :item="item"/>
      </div>
    </div>

    <button
        v-show="canScroll"
        class="rail__nav rail__nav--prev"
        type="button"
        aria-label="向左滚动"
        @click="scrollBy(-1)"
    >
      <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
        <path fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"
              stroke-linejoin="round" d="M15 5l-7 7 7 7"/>
      </svg>
    </button>
    <button
        v-show="canScroll"
        class="rail__nav rail__nav--next"
        type="button"
        aria-label="向右滚动"
        @click="scrollBy(1)"
    >
      <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
        <path fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"
              stroke-linejoin="round" d="M9 5l7 7-7 7"/>
      </svg>
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import PosterCard from './PosterCard.vue'

const props = withDefaults(defineProps<{
  list: Record<string, any>[]
  width?: string
}>(), {
  width: '182px'
})

const railEl = ref<HTMLElement | null>(null)
const canScroll = ref(false)
const itemWidth = computed(() => props.width)

const updateScrollable = () => {
  const el = railEl.value
  if (!el) return
  canScroll.value = el.scrollWidth - el.clientWidth > 8
}

// 横向滚动一屏
const scrollBy = (dir: number) => {
  const el = railEl.value
  if (!el) return
  el.scrollBy({ left: dir * Math.max(el.clientWidth * 0.8, 240), behavior: 'smooth' })
}

onMounted(() => {
  updateScrollable()
  window.addEventListener('resize', updateScrollable)
})
</script>

<style scoped>
.rail {
  position: relative;
}

.rail__track {
  display: flex;
  gap: 14px;
  overflow-x: auto;
  scroll-snap-type: x proximity;
  padding-bottom: 4px;
  scrollbar-width: none;
}

.rail__track::-webkit-scrollbar {
  display: none;
}

.rail__item {
  flex: 0 0 auto;
  scroll-snap-align: start;
}

.rail__nav {
  position: absolute;
  top: 40%;
  z-index: 3;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 38px;
  height: 38px;
  border-radius: var(--r-full);
  color: var(--fg);
  background: var(--bg-elevated);
  border: 1px solid var(--line);
  box-shadow: var(--shadow-md);
  opacity: 0;
  transition: opacity .2s var(--ease), background-color .2s var(--ease), color .2s var(--ease);
}

.rail__nav--prev {
  left: -12px;
}

.rail__nav--next {
  right: -12px;
}

.rail:hover .rail__nav {
  opacity: 1;
}

.rail__nav:hover {
  color: var(--accent);
  border-color: rgb(var(--glow-rgb) / .6);
}
</style>
