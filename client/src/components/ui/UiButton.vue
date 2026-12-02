<template>
  <button
      :type="nativeType"
      class="ui-btn"
      :class="[`ui-btn--${variant}`, { 'ui-btn--sm': size === 'sm', 'ui-btn--circle': circle }]"
      :disabled="disabled || loading"
      :title="title"
      :aria-label="circle ? title : undefined"
  >
    <span v-if="loading" class="ui-btn__spin"/>
    <UiIcon v-else-if="icon" :name="icon" :size="size === 'sm' ? 14 : 15"/>
    <slot/>
  </button>
</template>

<script setup lang="ts">
import UiIcon from './UiIcon.vue'

/*
  按钮: variant 决定配色, circle 为纯图标圆按钮(此时 title 兼作无障碍标签与悬浮提示)
  样式在 styles/ui.css 的 .ui-btn
*/
withDefaults(defineProps<{
  variant?: 'default' | 'primary' | 'danger' | 'success' | 'text'
  size?: 'sm' | 'md'
  icon?: string
  circle?: boolean
  loading?: boolean
  disabled?: boolean
  title?: string
  nativeType?: 'button' | 'submit'
}>(), {
  variant: 'default',
  size: 'md',
  nativeType: 'button',
})
</script>
