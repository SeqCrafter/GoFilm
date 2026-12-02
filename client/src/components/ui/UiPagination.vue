<template>
  <div v-if="!(hideOnSinglePage && pageCount <= 1 && !pageSizes)" class="ui-pager">
    <span v-if="total !== undefined" class="ui-pager__total">共 {{ total }} 条</span>

    <div class="ui-pager__pages">
      <button type="button" class="ui-pager__btn" :disabled="current <= 1" aria-label="上一页" @click="go(current - 1)">
        <UiIcon name="chevron-left" :size="14"/>
      </button>
      <template v-for="(p, i) in pages" :key="i">
        <span v-if="p === '...'" class="ui-pager__dots">…</span>
        <button v-else type="button" class="ui-pager__btn" :class="{ 'is-active': p === current }"
                :aria-current="p === current ? 'page' : undefined" @click="go(Number(p))">{{ p }}</button>
      </template>
      <button type="button" class="ui-pager__btn" :disabled="current >= pageCount" aria-label="下一页"
              @click="go(current + 1)">
        <UiIcon name="chevron-right" :size="14"/>
      </button>
    </div>

    <div v-if="pageSizes" class="ui-pager__size">
      <UiSelect :model-value="pageSize" :options="sizeOptions" size="sm" @change="changeSize"/>
    </div>

    <label v-if="jumper && pageCount > 1" class="ui-pager__jump">
      前往
      <input class="ui-pager__jump-input" inputmode="numeric" :value="current" @change="jump"/>
      页
    </label>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import UiIcon from './UiIcon.vue'
import UiSelect from './UiSelect.vue'

/*
  后台分页, 替代 el-pagination
  页码或每页条数变化后触发 change(current, pageSize), 由页面重新拉取数据
*/
const props = withDefaults(defineProps<{
  current: number
  pageSize?: number
  total?: number
  pageCount?: number
  pageSizes?: number[]
  jumper?: boolean
  hideOnSinglePage?: boolean
}>(), { pageSize: 10 })

const emit = defineEmits<{
  (e: 'update:current', v: number): void
  (e: 'update:pageSize', v: number): void
  (e: 'change', current: number, pageSize: number): void
}>()

const pageCount = computed(() => {
  if (props.pageCount && props.pageCount > 0) return props.pageCount
  if (props.total !== undefined) return Math.max(1, Math.ceil(props.total / (props.pageSize || 10)))
  return 1
})

const sizeOptions = computed(() => (props.pageSizes || []).map((n) => ({ label: `${n} 条/页`, value: n })))

const pages = computed<(number | string)[]>(() => {
  const total = pageCount.value
  const cur = props.current
  if (total <= 7) return Array.from({ length: total }, (_, i) => i + 1)
  const list: (number | string)[] = [1]
  const start = Math.max(2, cur - 2)
  const end = Math.min(total - 1, cur + 2)
  if (start > 2) list.push('...')
  for (let i = start; i <= end; i++) list.push(i)
  if (end < total - 1) list.push('...')
  list.push(total)
  return list
})

const go = (p: number) => {
  if (p < 1 || p > pageCount.value || p === props.current) return
  emit('update:current', p)
  emit('change', p, props.pageSize)
}

const changeSize = (size: number) => {
  emit('update:pageSize', size)
  emit('update:current', 1)
  emit('change', 1, size)
}

const jump = (e: Event) => {
  const el = e.target as HTMLInputElement
  const p = Math.min(pageCount.value, Math.max(1, Math.round(Number(el.value)) || 1))
  el.value = String(p)
  go(p)
}
</script>

<style scoped>
.ui-pager {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: .75rem;
  font-size: 13px;
  color: var(--fg-subtle);
}

.ui-pager__pages {
  display: flex;
  align-items: center;
  gap: .3rem;
}

.ui-pager__btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 32px;
  height: 32px;
  padding: 0 .4rem;
  font-size: 13px;
  border-radius: var(--r-full);
  border: 1px solid var(--line);
  background: var(--bg-elevated);
  transition: all .18s var(--ease);
}

.ui-pager__btn:hover:not(:disabled):not(.is-active) {
  color: var(--accent);
  border-color: rgb(var(--glow-rgb) / .6);
}

.ui-pager__btn.is-active {
  color: var(--accent-ink);
  background: var(--accent);
  border-color: var(--accent);
}

.ui-pager__btn:disabled {
  opacity: .4;
  cursor: not-allowed;
}

.ui-pager__dots {
  padding: 0 .15rem;
  color: var(--fg-faint);
}

.ui-pager__size {
  width: 116px;
}

.ui-pager__jump {
  display: inline-flex;
  align-items: center;
  gap: .35rem;
}

.ui-pager__jump-input {
  width: 48px;
  height: 30px;
  text-align: center;
  font-size: 13px;
  border-radius: var(--r-xs);
  border: 1px solid var(--line-strong);
  background: var(--bg);
  outline: none;
}

.ui-pager__jump-input:focus {
  border-color: var(--accent);
}

@media (max-width: 640px) {
  .ui-pager {
    justify-content: center;
  }

  .ui-pager__jump {
    display: none;
  }
}
</style>
