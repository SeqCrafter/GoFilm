<template>
  <div class="marquee" role="note" :title="text">
    <svg class="marquee__icon" viewBox="0 0 24 24" width="16" height="16" aria-hidden="true"><path fill="currentColor" d="M4 9.5h3l5-3.5v12l-5-3.5H4a1 1 0 01-1-1v-3a1 1 0 011-1zm12.2-1.8a5.5 5.5 0 010 8.6l-1-1.2a4 4 0 000-6.2zM19 5.6a9 9 0 010 12.8l-1-1.2a7.4 7.4 0 000-10.4z"/></svg>
    <details class="marquee__notice">
      <summary>{{ text }}</summary>
    </details>
  </div>
</template>

<script setup lang="ts">
withDefaults(defineProps<{ text?: string }>(), { text: '本站资源均收集于互联网，仅供学习交流' })
</script>

<style scoped>
.marquee { display: flex; align-items: flex-start; gap: 8px; padding: 8px 2px; margin-top: 4px; color: var(--fg-subtle); }
.marquee__icon { flex: 0 0 auto; margin-top: 3px; color: var(--accent); }
.marquee__notice { flex: 1; min-width: 0; font-size: 12px; line-height: 1.6; }
.marquee__notice summary { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; cursor: pointer; list-style: none; }
.marquee__notice summary::-webkit-details-marker { display: none; }
.marquee__notice summary:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.marquee__notice[open] summary { white-space: normal; overflow-wrap: anywhere; }
</style>
