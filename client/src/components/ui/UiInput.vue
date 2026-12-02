<template>
  <textarea
      v-if="type === 'textarea'"
      class="ui-control ui-textarea"
      :class="{ 'is-disabled': disabled }"
      :value="modelValue ?? ''"
      :rows="rows"
      :placeholder="placeholder"
      :disabled="disabled"
      @input="onInput"
  />
  <label v-else class="ui-control" :class="{ 'is-disabled': disabled, 'has-prefix': prefix }">
    <span v-if="prefix" class="ui-input__prefix">{{ prefix }}</span>
    <UiIcon v-if="icon" class="ui-control__affix" :name="icon" :size="15"/>
    <input
        class="ui-control__native"
        :type="nativeType"
        :value="modelValue ?? ''"
        :placeholder="placeholder"
        :disabled="disabled"
        :autocomplete="autocomplete"
        @input="onInput"
        @keydown.enter="emit('enter')"
    />
    <button v-if="clearable && String(modelValue ?? '').length > 0 && !disabled" type="button"
            class="ui-control__affix ui-control__affix--btn" aria-label="清空" @click.prevent="clear">
      <UiIcon name="close" :size="13"/>
    </button>
    <button v-if="type === 'password'" type="button" class="ui-control__affix ui-control__affix--btn"
            :aria-label="reveal ? '隐藏密码' : '显示密码'" @click.prevent="reveal = !reveal">
      <UiIcon :name="reveal ? 'eye-off' : 'eye'" :size="15"/>
    </button>
    <slot name="suffix"/>
  </label>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import UiIcon from './UiIcon.vue'

/*
  文本输入: text / password / textarea
  number 修饰: 传 number 时把输入值转成数字(空串保持空串)
*/
const props = withDefaults(defineProps<{
  modelValue?: string | number | null
  type?: 'text' | 'password' | 'textarea'
  placeholder?: string
  prefix?: string
  icon?: string
  clearable?: boolean
  disabled?: boolean
  number?: boolean
  rows?: number
  autocomplete?: string
}>(), { type: 'text', rows: 3, autocomplete: 'off' })

const emit = defineEmits<{
  (e: 'update:modelValue', v: string | number): void
  (e: 'enter'): void
}>()

const reveal = ref(false)
const nativeType = computed(() => (props.type === 'password' && !reveal.value ? 'password' : 'text'))

const onInput = (e: Event) => {
  const raw = (e.target as HTMLInputElement).value
  if (props.number && raw.trim() !== '' && !Number.isNaN(Number(raw))) {
    emit('update:modelValue', Number(raw))
  } else {
    emit('update:modelValue', raw)
  }
}

const clear = () => emit('update:modelValue', '')
</script>

<style scoped>
.ui-textarea {
  display: block;
  min-height: 80px;
  padding: .55rem .75rem;
  font: inherit;
  font-size: 13.5px;
  line-height: 1.6;
  resize: vertical;
  outline: none;
}

.ui-textarea::placeholder {
  color: var(--fg-faint);
}

.has-prefix {
  padding-left: 0;
  overflow: hidden;
}

.ui-input__prefix {
  display: inline-flex;
  align-items: center;
  align-self: stretch;
  flex: 0 0 auto;
  min-width: 84px;
  padding: 0 .75rem;
  font-size: 12.5px;
  color: var(--fg-subtle);
  background: var(--surface);
  border-right: 1px solid var(--line);
}
</style>
