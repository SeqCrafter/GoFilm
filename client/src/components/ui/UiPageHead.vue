<template>
  <header class="ui-page-head">
    <div class="ui-page-head__text">
      <span v-if="eyebrow" class="eyebrow">{{ eyebrow }}</span>
      <h1 class="display-md ui-page-head__title">{{ title }}</h1>
      <p v-if="desc" class="ui-page-head__desc">{{ desc }}</p>
    </div>
    <div v-if="$slots.default" class="ui-page-head__actions">
      <slot/>
    </div>
  </header>
</template>

<script setup lang="ts">
// 后台页面标题区: 英文 eyebrow + 衬线标题 + 说明, 右侧放操作按钮
defineProps<{ title: string, eyebrow?: string, desc?: string }>()
</script>

<style scoped>
.ui-page-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 1rem;
  margin-bottom: 1.25rem;
}

.ui-page-head__title {
  margin-top: .55rem;
}

.ui-page-head__desc {
  margin-top: .35rem;
  font-size: 13px;
  color: var(--fg-subtle);
}

.ui-page-head__actions {
  display: flex;
  flex-wrap: wrap;
  gap: .5rem;
}
</style>
