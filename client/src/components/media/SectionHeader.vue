<template>
  <div class="section-head">
    <div class="section-head__heading">
      <span v-if="eyebrow" class="eyebrow" lang="en">{{ eyebrow }}</span>
      <h2 class="section-head__title">{{ title }}</h2>
    </div>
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
.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 4px 16px;
  margin-bottom: 12px;
}

.section-head__heading {
  display: grid;
  justify-items: start;
  gap: 5px;
  min-width: 0;
}

.section-head__title {
  font: 600 clamp(1.35rem, 2.2vw, 1.85rem)/1.25 var(--font-display);
  color: var(--fg);
}

.section-head__aside {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px;
  min-width: 0;
}

.section-head__aside:empty {
  display: none;
}

.section-head__more {
  display: inline-flex;
  align-items: center;
  min-height: 44px;
  gap: 6px;
  font-size: 13px;
  font-weight: 500;
  color: var(--fg-subtle);
  white-space: nowrap;
  transition: color .2s var(--ease);
}

.section-head__more svg { transition: transform .24s var(--ease); }
.section-head__more:hover { color: var(--accent); }
.section-head__more:hover svg { transform: translateX(3px); }

@media (max-width: 640px) {
  .section-head { margin-bottom: 8px; }
}
</style>
