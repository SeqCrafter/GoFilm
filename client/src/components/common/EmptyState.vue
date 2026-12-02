<template>
  <div class="empty">
    <div class="empty__art" aria-hidden="true">
      <span/>
      <span/>
      <span/>
    </div>
    <p class="empty__text">{{ text }}</p>
    <slot/>
  </div>
</template>

<script setup lang="ts">
withDefaults(defineProps<{ text?: string }>(), {
  text: '暂无相关数据'
})
</script>

<style scoped>
.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 1rem;
  padding: clamp(2.5rem, 6vw, 4rem) 1rem;
  text-align: center;
}

.empty__art {
  display: flex;
  align-items: flex-end;
  gap: .4rem;
  height: 46px;
}

.empty__art span {
  display: block;
  width: 12px;
  border-radius: 4px;
  background: var(--surface-3);
}

.empty__art span:nth-child(1) {
  height: 24px;
}

.empty__art span:nth-child(2) {
  height: 46px;
  background: var(--surface-2);
}

.empty__art span:nth-child(3) {
  height: 32px;
}

.empty__text {
  font-size: 14px;
  color: var(--fg-subtle);
}
</style>
