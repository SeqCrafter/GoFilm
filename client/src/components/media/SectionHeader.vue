<template>
  <div class="section-head">
    <h2 class="section-head__title">{{ title }}</h2>
    <div class="section-head__aside">
      <slot name="chips"/>
      <RouterLink v-if="to" class="section-head__more" :to="to">
        {{ moreText }}
        <svg viewBox="0 0 24 24" width="14" height="14" aria-hidden="true"><path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" d="M5 12h13M13 6l6 6-6 6"/></svg>
      </RouterLink>
    </div>
  </div>
</template>

<script setup lang="ts">
withDefaults(defineProps<{ title: string, eyebrow?: string, moreText?: string, to?: string | Record<string, any> }>(), { moreText: '查看全部' })
</script>

<style scoped>
.section-head { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 8px 20px; margin-bottom: 16px; }
.section-head__title { font: 600 clamp(20px, 2vw, 25px)/1.4 var(--font-sans); color: var(--fg); }
.section-head__aside { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; justify-content: flex-end; }
.section-head__more { display: inline-flex; align-items: center; justify-content: center; min-height: 40px; gap: 6px; margin-left: 8px; font-size: 13px; color: var(--fg-subtle); white-space: nowrap; transition: color .2s var(--ease); }
.section-head__more:hover { color: var(--accent); }
@media (max-width: 720px) {
  .section-head { gap: 8px; }
  .section-head__aside { gap: 4px; max-width: 100%; }
  .section-head__aside :deep(.chip) { font-size: 12px; }
}
</style>
