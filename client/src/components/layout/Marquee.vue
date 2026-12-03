<template>
  <div class="marquee" role="note" :title="text" :style="{ '--marquee-duration': `${duration}s` }">
    <svg class="marquee__icon" viewBox="0 0 24 24" width="15" height="15" aria-hidden="true"><path fill="currentColor" d="M4 9.5h3l5-3.5v12l-5-3.5H4a1 1 0 01-1-1v-3a1 1 0 011-1zm12.2-1.8a5.5 5.5 0 010 8.6l-1-1.2a4 4 0 000-6.2zM19 5.6a9 9 0 010 12.8l-1-1.2a7.4 7.4 0 000-10.4z"/></svg>
    <details class="marquee__notice">
      <summary ref="viewport">
        <span class="sr-only">{{ text }}</span>
        <span ref="content" class="marquee__measure marquee__text" aria-hidden="true">{{ text }}</span>
        <span class="marquee__track" aria-hidden="true">
          <span v-for="group in 2" :key="group" class="marquee__group">
            <span v-for="copy in copies" :key="copy" class="marquee__text">{{ text }}</span>
          </span>
        </span>
        <span class="marquee__full">{{ text }}</span>
      </summary>
    </details>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'

withDefaults(defineProps<{ text?: string }>(), { text: '本站资源均收集于互联网，仅供学习交流' })
const viewport = ref<HTMLElement | null>(null)
const content = ref<HTMLElement | null>(null)
const copies = ref(2)
const duration = ref(20)
let observer: ResizeObserver | undefined
const measure = () => {
  if (!viewport.value || !content.value) return
  const segmentWidth = content.value.getBoundingClientRect().width
  copies.value = Math.max(2, Math.ceil(viewport.value.clientWidth / segmentWidth) + 1)
  duration.value = Math.max(12, (copies.value * segmentWidth) / 35)
}
onMounted(() => {
  observer = new ResizeObserver(measure)
  if (viewport.value) observer.observe(viewport.value)
  if (content.value) observer.observe(content.value)
  measure()
})
onBeforeUnmount(() => observer?.disconnect())
</script>

<style scoped>
/* 公告始终连续向右滚动；展开后可静态阅读全文。 */
.marquee {
  display: flex;
  align-items: flex-start;
  gap: 9px;
  margin-top: 18px;
  padding: 8px 16px 8px 14px;
  border: 1px solid var(--line-strong);
  border-radius: var(--r-full);
  background: color-mix(in srgb, var(--surface) 58%, transparent);
  color: var(--fg-muted);
}
.marquee__icon { flex: 0 0 auto; margin-top: 2px; color: var(--accent); }
.marquee__notice { flex: 1; min-width: 0; font-size: 12.5px; line-height: 1.6; letter-spacing: .01em; }
.marquee__notice summary { position: relative; display: block; overflow: hidden; cursor: pointer; list-style: none; }
.marquee__notice summary::-webkit-details-marker { display: none; }
.marquee__notice summary:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; border-radius: 4px; }
.sr-only { position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px; overflow: hidden; clip: rect(0, 0, 0, 0); white-space: nowrap; border: 0; }
.marquee__measure { position: absolute; top: 0; left: 0; width: max-content; visibility: hidden; white-space: nowrap; pointer-events: none; }
.marquee__track { display: flex; width: max-content; animation: marquee-right var(--marquee-duration) linear infinite; }
.marquee__group { display: flex; flex: none; }
.marquee__text { flex: none; padding-right: 48px; white-space: nowrap; }
.marquee:hover .marquee__track, .marquee:focus-within .marquee__track { animation-play-state: paused; }
.marquee__full { display: none; }
.marquee__notice[open] .marquee__track { display: none; }
.marquee__notice[open] .marquee__full { display: block; overflow-wrap: anywhere; }
@keyframes marquee-right { from { transform: translateX(-50%); } to { transform: translateX(0); } }
@media (prefers-reduced-motion: reduce) {
  .marquee__track { display: none; }
  .marquee__full { display: block; overflow-wrap: anywhere; }
}
@media (max-width: 640px) {
  .marquee { margin-top: 14px; padding: 7px 14px 7px 12px; }
}
</style>
