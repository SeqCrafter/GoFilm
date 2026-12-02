<template>
  <div class="topic">
    <div class="shell topic__inner">
      <header class="topic__head">
        <span class="eyebrow">Collections</span>
        <h1 class="display-md">专题合集</h1>
      </header>

      <div v-if="list.length" class="topic__grid">
        <RouterLink v-for="t in list" :key="t.id" class="tile" :to="`/topic/${t.id}`">
          <img v-if="t.cover" :src="t.cover" :alt="t.name" loading="lazy"/>
          <span class="tile__mask"/>
          <span class="tile__label serif">{{ t.name }}</span>
          <span class="tile__count">{{ t.total }} 部影片</span>
        </RouterLink>
      </div>
      <EmptyState v-else text="暂无专题合集, 可在管理后台添加"/>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ApiGet } from '@/utils/request'
import EmptyState from '@/components/common/EmptyState.vue'

const list = ref<any[]>([])

onMounted(() => {
  ApiGet('/topic/list').then((resp: any) => {
    if (resp?.code === 0 && Array.isArray(resp.data)) list.value = resp.data
  })
})
</script>

<style scoped>
.topic {
  padding-top: 2rem;
}

.topic__head {
  display: flex;
  flex-direction: column;
  gap: .5rem;
  margin-bottom: 2rem;
}

.topic__grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 1.15rem;
}

.tile {
  position: relative;
  height: 190px;
  border-radius: var(--r-xl);
  overflow: hidden;
  background: var(--surface-3);
  border: 1px solid var(--line);
  transition: transform .3s var(--ease), border-color .3s var(--ease);
}

.tile:hover {
  transform: translateY(-4px);
  border-color: rgb(var(--glow-rgb) / .6);
}

.tile img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform .6s var(--ease);
}

.tile:hover img {
  transform: scale(1.05);
}

.tile__mask {
  position: absolute;
  inset: 0;
  background: linear-gradient(to top, rgb(0 0 0 / .74) 0%, rgb(0 0 0 / .1) 60%, transparent 100%);
}

.tile__label {
  position: absolute;
  left: 1.2rem;
  bottom: 2.4rem;
  font-size: 22px;
  font-weight: 600;
  color: #fff;
}

.tile__count {
  position: absolute;
  left: 1.25rem;
  bottom: 1.15rem;
  font-size: 12px;
  color: rgb(255 255 255 / .72);
}
</style>
