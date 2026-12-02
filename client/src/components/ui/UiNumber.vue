<template>
  <div class="ui-control ui-number" :class="{ 'is-disabled': disabled }">
    <button type="button" class="ui-number__btn" aria-label="减少" :disabled="disabled || atMin" @click="step(-1)">−</button>
    <input
        class="ui-control__native ui-number__input"
        inputmode="numeric"
        :value="modelValue"
        :disabled="disabled"
        @change="onChange"
        @keydown.up.prevent="step(1)"
        @keydown.down.prevent="step(-1)"
    />
    <span v-if="unit" class="ui-number__unit">{{ unit }}</span>
    <button type="button" class="ui-number__btn" aria-label="增加" :disabled="disabled || atMax" @click="step(1)">+</button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

/*
  数字输入: 失焦/回车时按 min/max 收敛, 并对齐到 step 的整数倍(等价于 el-input-number 的 step-strictly)
*/
const props = withDefaults(defineProps<{
  modelValue: number
  min?: number
  max?: number
  step?: number
  unit?: string
  disabled?: boolean
}>(), { min: -Infinity, max: Infinity, step: 1 })

const emit = defineEmits<{ (e: 'update:modelValue', v: number): void }>()

const atMin = computed(() => props.modelValue <= props.min)
const atMax = computed(() => props.modelValue >= props.max)

const normalize = (v: number) => {
  if (Number.isNaN(v)) v = Number.isFinite(props.min) ? props.min : 0
  v = Math.round(v / props.step) * props.step
  return Math.min(props.max, Math.max(props.min, v))
}

const step = (d: number) => emit('update:modelValue', normalize((Number(props.modelValue) || 0) + d * props.step))

const onChange = (e: Event) => {
  const el = e.target as HTMLInputElement
  const v = normalize(Number(el.value))
  el.value = String(v)
  emit('update:modelValue', v)
}
</script>

<style scoped>
.ui-number {
  width: 168px;
  padding: 0;
  overflow: hidden;
}

.ui-number__input {
  text-align: center;
}

.ui-number__unit {
  font-size: 12px;
  color: var(--fg-faint);
}

.ui-number__btn {
  flex: 0 0 34px;
  align-self: stretch;
  font-size: 16px;
  color: var(--fg-subtle);
  background: var(--surface);
  transition: color .18s var(--ease), background-color .18s var(--ease);
}

.ui-number__btn:first-child {
  border-right: 1px solid var(--line);
}

.ui-number__btn:last-child {
  border-left: 1px solid var(--line);
}

.ui-number__btn:hover:not(:disabled) {
  color: var(--accent);
  background: var(--surface-2);
}

.ui-number__btn:disabled {
  opacity: .4;
  cursor: not-allowed;
}
</style>
