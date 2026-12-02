<template>
  <div class="marquee" role="note" :title="text">
    <svg class="marquee__icon" viewBox="0 0 24 24" width="15" height="15" aria-hidden="true"><path fill="currentColor" d="M4 9.5h3l5-3.5v12l-5-3.5H4a1 1 0 01-1-1v-3a1 1 0 011-1zm12.2-1.8a5.5 5.5 0 010 8.6l-1-1.2a4 4 0 000-6.2zM19 5.6a9 9 0 010 12.8l-1-1.2a7.4 7.4 0 000-10.4z"/></svg>
    <details class="marquee__notice">
      <summary>{{ text }}</summary>
    </details>
  </div>
</template>

<script setup lang="ts">
withDefaults(defineProps<{ text?: string }>(), { text: '本站资源均收集于互联网，仅供学习交流' })
</script>

<style scoped>
/* 公告条: 一条浅底胶囊, 比裸文字更像"站点公告", 又不抢首屏 */
.marquee {
  display: flex;
  align-items: flex-start;
  gap: 9px;
  margin-top: 18px;
  padding: 8px 16px 8px 14px;
  border-radius: var(--r-full);
  background: color-mix(in srgb, var(--surface) 58%, transparent);
  color: var(--fg-muted);
}
.marquee__icon { flex: 0 0 auto; margin-top: 2px; color: var(--accent); }
.marquee__notice { flex: 1; min-width: 0; font-size: 12.5px; line-height: 1.6; letter-spacing: .01em; }
.marquee__notice summary { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; cursor: pointer; list-style: none; }
.marquee__notice summary::-webkit-details-marker { display: none; }
.marquee__notice summary:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; border-radius: 4px; }
.marquee__notice[open] summary { display: block; overflow: visible; overflow-wrap: anywhere; }
@media (max-width: 640px) {
  .marquee { margin-top: 14px; padding: 7px 14px 7px 12px; align-items: flex-start; }
}
</style>
