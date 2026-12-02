<template>
  <span class="ui-tag" :class="`ui-tag--${type}`"><slot/></span>
</template>

<script setup lang="ts">
withDefaults(defineProps<{
  type?: 'default' | 'accent' | 'success' | 'warning' | 'danger' | 'info'
}>(), { type: 'default' })
</script>

<style scoped>
.ui-tag {
  --tag-c: var(--fg-subtle);
  display: inline-flex;
  align-items: center;
  max-width: 100%;
  height: 24px;
  padding: 0 .6rem;
  font-size: 12px;
  font-weight: 500;
  line-height: 1;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--tag-c);
  border-radius: var(--r-full);
  background: color-mix(in srgb, var(--tag-c) 11%, transparent);
  border: 1px solid color-mix(in srgb, var(--tag-c) 20%, transparent);
}

.ui-tag--accent { --tag-c: var(--accent); }
.ui-tag--success { --tag-c: var(--success); }
.ui-tag--warning { --tag-c: var(--warning); }
.ui-tag--danger { --tag-c: var(--danger); }
.ui-tag--info { --tag-c: var(--info); }
</style>
