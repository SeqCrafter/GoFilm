<template>
  <div class="marquee" role="marquee">
    <svg class="marquee__icon" viewBox="0 0 24 24" width="16" height="16" aria-hidden="true">
      <path fill="currentColor"
            d="M4 9.5h3l5-3.5v12l-5-3.5H4a1 1 0 01-1-1v-3a1 1 0 011-1zm12.2-1.8a5.5 5.5 0 010 8.6l-1-1.2a4 4 0 000-6.2zM19 5.6a9 9 0 010 12.8l-1-1.2a7.4 7.4 0 000-10.4z"/>
    </svg>
    <div class="marquee__viewport">
      <div class="marquee__track">
        <span v-for="(t, i) in loopText" :key="i" class="marquee__text">{{ t }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  text?: string
}>(), {
  text: '欢迎使用 Destiny TV · 如遇卡顿 尝试刷新 · 本站资源均收集于互联网，仅供学习交流'
})

// 重复拼接以形成无缝滚动
const loopText = computed(() => {
  const arr: string[] = []
  for (let i = 0; i < 8; i++) arr.push(props.text)
  return arr
})
</script>

<style scoped>
.marquee {
  display: flex;
  align-items: center;
  gap: .6rem;
  height: 46px;
  padding: 0 1.1rem;
  margin-top: 1rem;
  border-radius: var(--r-full);
  background: var(--bg-elevated);
  border: 1px solid var(--line);
  color: var(--fg-subtle);
  overflow: hidden;
}

.marquee__icon {
  flex: 0 0 auto;
  color: var(--accent);
}

.marquee__viewport {
  flex: 1 1 auto;
  overflow: hidden;
  mask-image: linear-gradient(90deg, transparent, #000 6%, #000 94%, transparent);
  -webkit-mask-image: linear-gradient(90deg, transparent, #000 6%, #000 94%, transparent);
}

.marquee__track {
  display: flex;
  width: max-content;
  animation: marquee-scroll 40s linear infinite;
}

.marquee__text {
  padding-right: 3rem;
  font-size: 13.5px;
  white-space: nowrap;
}

@keyframes marquee-scroll {
  from {
    transform: translateX(0);
  }

  to {
    transform: translateX(-50%);
  }
}

.marquee:hover .marquee__track {
  animation-play-state: paused;
}
</style>
