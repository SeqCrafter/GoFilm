<template>
  <button
      type="button"
      role="switch"
      class="ui-switch"
      :class="{ 'is-on': modelValue, 'is-disabled': disabled }"
      :aria-checked="modelValue"
      :disabled="disabled"
      @click="toggle"
  >
    <span class="ui-switch__track"><span class="ui-switch__thumb"/></span>
    <span v-if="activeText || inactiveText" class="ui-switch__text">{{ modelValue ? activeText : inactiveText }}</span>
  </button>
</template>

<script setup lang="ts">
const props = defineProps<{
  modelValue: boolean
  activeText?: string
  inactiveText?: string
  disabled?: boolean
}>()

// change 在 v-model 更新之后触发, 回调里读到的已是新值
const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'change', v: boolean): void
}>()

const toggle = () => {
  if (props.disabled) return
  const v = !props.modelValue
  emit('update:modelValue', v)
  emit('change', v)
}
</script>

<style scoped>
.ui-switch {
  display: inline-flex;
  align-items: center;
  gap: .45rem;
  font-size: 12.5px;
  color: var(--fg-subtle);
}

.ui-switch__track {
  position: relative;
  flex: 0 0 auto;
  width: 36px;
  height: 20px;
  border-radius: var(--r-full);
  background: var(--surface-3);
  transition: background-color .2s var(--ease);
}

.ui-switch__thumb {
  position: absolute;
  top: 2px;
  left: 2px;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: #fff;
  box-shadow: 0 1px 3px rgb(0 0 0 / .2);
  transition: transform .2s var(--ease);
}

.ui-switch.is-on .ui-switch__track {
  background: var(--accent);
}

.ui-switch.is-on .ui-switch__thumb {
  transform: translateX(16px);
}

.ui-switch.is-on .ui-switch__text {
  color: var(--accent);
}

.ui-switch.is-disabled {
  opacity: .5;
  cursor: not-allowed;
}
</style>
