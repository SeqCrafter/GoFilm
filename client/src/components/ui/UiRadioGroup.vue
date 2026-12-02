<template>
  <div class="ui-radio" role="radiogroup">
    <button
        v-for="opt in options"
        :key="String(opt.value)"
        type="button"
        role="radio"
        class="ui-radio__item"
        :class="{ 'is-active': opt.value === modelValue }"
        :aria-checked="opt.value === modelValue"
        :disabled="opt.disabled"
        :title="opt.hint"
        @click="pick(opt)"
    >{{ opt.label }}</button>
  </div>
</template>

<script setup lang="ts">
import type { UiOption } from './types'
/*
  单选分段按钮, 替代 el-radio-group; hint 作为悬浮说明
*/
const props = defineProps<{ modelValue: any, options: UiOption[] }>()
const emit = defineEmits<{
  (e: 'update:modelValue', v: any): void
  (e: 'change', v: any): void
}>()

const pick = (opt: UiOption) => {
  if (opt.disabled || opt.value === props.modelValue) return
  emit('update:modelValue', opt.value)
  emit('change', opt.value)
}
</script>

<style scoped>
.ui-radio {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 3px;
  padding: 3px;
  border-radius: var(--r-full);
  background: var(--surface);
  border: 1px solid var(--line);
}

.ui-radio__item {
  height: 28px;
  padding: 0 .85rem;
  font-size: 13px;
  color: var(--fg-subtle);
  border-radius: var(--r-full);
  transition: all .18s var(--ease);
}

.ui-radio__item:hover:not(:disabled):not(.is-active) {
  color: var(--fg);
  background: var(--surface-2);
}

.ui-radio__item.is-active {
  color: var(--accent-ink);
  background: var(--accent);
}

.ui-radio__item:disabled {
  opacity: .4;
  cursor: not-allowed;
}
</style>
