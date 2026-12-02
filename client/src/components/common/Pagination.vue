<template>
  <div class="pager" v-if="pageCount > 1">
    <button class="pager__btn" :disabled="current <= 1" aria-label="上一页" @click="go(current - 1)">
      <svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true">
        <path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" d="M15 6l-6 6 6 6"/>
      </svg>
    </button>

    <template v-for="(p, i) in pages" :key="i">
      <span v-if="p === '...'" class="pager__dots">…</span>
      <button
          v-else
          class="pager__btn pager__btn--num"
          :class="{ 'is-active': p === current }"
          @click="go(Number(p))"
      >{{ p }}</button>
    </template>

    <button class="pager__btn" :disabled="current >= pageCount" aria-label="下一页" @click="go(current + 1)">
      <svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true">
        <path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" d="M9 6l6 6-6 6"/>
      </svg>
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  current: number
  pageCount: number
}>(), {
  current: 1,
  pageCount: 1
})

const emit = defineEmits<{ (e: 'change', page: number): void }>()

// 生成带省略号的分页序列
const pages = computed<(number | string)[]>(() => {
  const total = props.pageCount
  const cur = props.current
  if (total <= 7) {
    return Array.from({ length: total }, (_, i) => i + 1)
  }
  const list: (number | string)[] = [1]
  const start = Math.max(2, cur - 1)
  const end = Math.min(total - 1, cur + 1)
  if (start > 2) list.push('...')
  for (let i = start; i <= end; i++) list.push(i)
  if (end < total - 1) list.push('...')
  list.push(total)
  return list
})

const go = (p: number) => {
  if (p < 1 || p > props.pageCount || p === props.current) return
  emit('change', p)
}
</script>

<style scoped>
.pager {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: .4rem;
  margin-top: 2.5rem;
  flex-wrap: wrap;
}

.pager__btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 40px;
  min-width: 40px;
  padding: 0 .6rem;
  font-size: 14px;
  color: var(--fg-muted);
  border-radius: var(--r-full);
  background: transparent;
  transition: all .2s var(--ease);
}

.pager__btn:hover:not(:disabled):not(.is-active) {
  color: var(--fg);
  background: rgb(28 24 20 / .06);
}

.pager__btn:disabled {
  opacity: .4;
  cursor: not-allowed;
}

.pager__btn--num {
  padding: 0;
}

.pager__btn.is-active {
  color: var(--accent-ink);
  background: var(--accent);
  box-shadow: var(--shadow-glow);
}

.pager__dots {
  padding: 0 .2rem;
  color: var(--fg-faint);
}
</style>
