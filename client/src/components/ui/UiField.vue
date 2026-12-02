<template>
  <div class="ui-field" :class="{ 'ui-field--stack': stack }">
    <label v-if="label" class="ui-field__label">{{ label }}</label>
    <div class="ui-field__body">
      <slot/>
      <p v-if="hint" class="ui-field__hint">{{ hint }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
/*
  表单项: 左侧标签 + 右侧控件, stack 为上下排列; hint 为控件下方的说明文字(替代 el-tooltip)
  标签宽度由父级 CSS 变量 --field-label-w 控制
*/
defineProps<{ label?: string, hint?: string, stack?: boolean }>()
</script>

<style scoped>
.ui-field {
  display: grid;
  grid-template-columns: var(--field-label-w, 88px) minmax(0, 1fr);
  align-items: start;
  gap: .75rem;
}

.ui-field + .ui-field {
  margin-top: .95rem;
}

.ui-field__label {
  padding-top: .5rem;
  font-size: 13px;
  color: var(--fg-subtle);
  line-height: 1.4;
}

.ui-field__body {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: .3rem;
  min-width: 0;
}

.ui-field__body > :deep(.ui-control),
.ui-field__body > :deep(textarea) {
  width: 100%;
}

.ui-field__hint {
  font-size: 12px;
  color: var(--fg-faint);
}

.ui-field--stack {
  grid-template-columns: minmax(0, 1fr);
  gap: .35rem;
}

.ui-field--stack .ui-field__label {
  padding-top: 0;
}

@media (max-width: 560px) {
  .ui-field {
    grid-template-columns: minmax(0, 1fr);
    gap: .35rem;
  }

  .ui-field__label {
    padding-top: 0;
  }
}
</style>
