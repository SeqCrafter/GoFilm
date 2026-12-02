<template>
  <div class="section-head">
    <div class="section-head__main">
      <span v-if="eyebrow" class="eyebrow">{{ eyebrow }}</span>
      <h2 class="display-md section-head__title">{{ title }}</h2>
    </div>

    <div class="section-head__aside">
      <slot name="chips"/>
      <RouterLink v-if="to" class="section-head__more" :to="to">
        {{ moreText }}
        <svg viewBox="0 0 24 24" width="14" height="14" aria-hidden="true">
          <path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"
                stroke-linejoin="round" d="M5 12h13M13 6l6 6-6 6"/>
        </svg>
      </RouterLink>
    </div>
  </div>
</template>

<script setup lang="ts">
withDefaults(defineProps<{
  title: string
  eyebrow?: string
  moreText?: string
  to?: string | Record<string, any>
}>(), {
  moreText: '查看全部'
})
</script>

<style scoped>
.section-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 1.5rem;
  margin-bottom: 1.5rem;
}

.section-head__main {
  display: flex;
  flex-direction: column;
  gap: .55rem;
  min-width: 0;
}

.section-head__title {
  color: var(--fg);
}

.section-head__aside {
  display: flex;
  align-items: center;
  gap: .35rem;
  flex-wrap: wrap;
  justify-content: flex-end;
}

.section-head__more {
  display: inline-flex;
  align-items: center;
  gap: .35rem;
  margin-left: .75rem;
  font-size: 13px;
  color: var(--fg-subtle);
  transition: color .2s var(--ease), gap .2s var(--ease);
  white-space: nowrap;
}

.section-head__more:hover {
  gap: .55rem;
  color: var(--accent);
}

@media (max-width: 720px) {
  .section-head {
    flex-direction: column;
    align-items: flex-start;
    gap: .75rem;
  }

  .section-head__aside {
    justify-content: flex-start;
    overflow-x: auto;
    width: 100%;
    padding-bottom: 2px;
  }
}
</style>
