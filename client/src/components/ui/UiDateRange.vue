<template>
  <div class="ui-control ui-range">
    <input class="ui-control__native" type="datetime-local" step="1" :value="toLocal(modelValue?.[0])"
           aria-label="起始时间" @change="set(0, $event)"/>
    <span class="ui-range__sep">至</span>
    <input class="ui-control__native" type="datetime-local" step="1" :value="toLocal(modelValue?.[1])"
           aria-label="终止时间" @change="set(1, $event)"/>
    <button v-if="modelValue?.[0] || modelValue?.[1]" type="button"
            class="ui-control__affix ui-control__affix--btn" aria-label="清空" @click="emit('update:modelValue', [])">
      <UiIcon name="close" :size="13"/>
    </button>
  </div>
</template>

<script setup lang="ts">
import UiIcon from './UiIcon.vue'

/*
  时间范围, 替代 el-date-picker type=datetimerange
  对外的值与原来一致: ['YYYY-MM-DD HH:mm:ss', 'YYYY-MM-DD HH:mm:ss'], 未选完整时为 []
*/
const props = defineProps<{ modelValue: string[] }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: string[]): void }>()

// 'YYYY-MM-DD HH:mm:ss' <-> 'YYYY-MM-DDTHH:mm:ss'
const toLocal = (v?: string) => (v ? v.replace(' ', 'T') : '')
const fromLocal = (v: string) => {
  if (!v) return ''
  const s = v.replace('T', ' ')
  return s.length === 16 ? `${s}:00` : s
}

const set = (i: 0 | 1, e: Event) => {
  const next = [props.modelValue?.[0] || '', props.modelValue?.[1] || '']
  next[i] = fromLocal((e.target as HTMLInputElement).value)
  emit('update:modelValue', next[0] || next[1] ? next : [])
}
</script>

<style scoped>
.ui-range {
  min-width: 0;
}

.ui-range .ui-control__native {
  min-width: 0;
  font-size: 12.5px;
}

.ui-range__sep {
  flex: 0 0 auto;
  font-size: 12px;
  color: var(--fg-faint);
}
</style>
