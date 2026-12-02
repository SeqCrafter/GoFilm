<template>
  <div class="rail">
    <div class="rail__track" ref="trackEl" @scroll.passive="updateScrollable">
      <div v-for="(item, i) in list" :key="item.id ?? i" class="rail__item" :style="width ? { '--poster-width': width } : undefined">
        <PosterCard :item="item"/>
      </div>
    </div>
    <button v-if="canScroll" class="rail__nav rail__nav--prev" type="button" aria-label="向左滚动" :disabled="atStart" @click="scrollBy(-1)">
      <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true"><path fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" d="M15 5l-7 7 7 7"/></svg>
    </button>
    <button v-if="canScroll" class="rail__nav rail__nav--next" type="button" aria-label="向右滚动" :disabled="atEnd" @click="scrollBy(1)">
      <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true"><path fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" d="M9 5l7 7-7 7"/></svg>
    </button>
  </div>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import PosterCard from './PosterCard.vue'
const props = defineProps<{ list: Record<string, any>[], width?: string }>()
const trackEl = ref<HTMLElement | null>(null)
const canScroll = ref(false)
const atStart = ref(true)
const atEnd = ref(false)
let observer: ResizeObserver | undefined
const updateScrollable = () => {
  const el = trackEl.value
  if (!el) return
  canScroll.value = el.scrollWidth - el.clientWidth > 8
  atStart.value = el.scrollLeft < 8
  atEnd.value = el.scrollWidth - el.clientWidth - el.scrollLeft < 8
}
const scrollBy = (dir: number) => {
  const el = trackEl.value
  if (!el) return
  el.scrollBy({ left: dir * Math.max(el.clientWidth * .8, 240), behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth' })
}
watch(() => props.list, async () => { await nextTick(); updateScrollable() })
onMounted(() => { observer = new ResizeObserver(updateScrollable); if (trackEl.value) observer.observe(trackEl.value); updateScrollable() })
onBeforeUnmount(() => observer?.disconnect())
</script>

<style scoped>
.rail { position: relative; }

.rail__track {
  display: flex;
  gap: 14px;
  overflow-x: auto;
  scroll-snap-type: x proximity;
  padding: 5px 0 8px;
  scrollbar-width: none;
}

.rail__track::-webkit-scrollbar { display: none; }

.rail__item {
  flex: 0 0 var(--poster-width, calc((100% - 84px) / 7));
  min-width: 0;
  scroll-snap-align: start;
}

.rail__item :deep(a:focus-visible) { outline-offset: -2px; }

.rail__nav {
  position: absolute;
  top: 37%;
  z-index: 3;
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  border-radius: var(--r-full);
  color: var(--fg);
  background: var(--bg-elevated);
  border: 1px solid var(--line);
  box-shadow: var(--shadow-md);
  transition: color .2s var(--ease), background-color .2s var(--ease);
}

.rail__nav--prev { left: 6px; }
.rail__nav--next { right: 6px; }
.rail__nav:disabled { visibility: hidden; }
.rail__nav:hover { color: var(--accent-strong); background: var(--surface); }

@media (max-width: 1200px) {
  .rail__item { flex-basis: var(--poster-width, calc((100% - 70px) / 6)); }
}

@media (max-width: 960px) {
  .rail__item { flex-basis: var(--poster-width, calc((100% - 42px) / 4)); }
}

@media (max-width: 640px) {
  .rail__track { gap: 12px; }
  .rail__item { flex-basis: var(--poster-width, calc((100% - 24px) / 2.45)); }
}

@media (max-width: 640px) and (hover: none) {
  .rail__nav { display: none; }
}
</style>
