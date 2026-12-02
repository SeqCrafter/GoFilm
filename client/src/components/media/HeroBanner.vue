<template>
  <section class="hero">
    <div class="hero__stage" @mouseenter="paused = true" @mouseleave="paused = false">
      <template v-if="banners.length">
        <TransitionGroup name="hero-fade">
          <div v-for="(b, i) in banners" v-show="i === active" :key="b.id || i" class="hero__slide">
            <img class="hero__bg" :src="b.picture || b.poster" :alt="b.name" @error="onImgError"/>
          </div>
        </TransitionGroup>
      </template>
      <div v-else class="hero__slide hero__slide--empty"/>

      <div class="hero__fade"/>

      <div class="hero__content shell">
        <div v-if="current" class="hero__info">
          <div class="hero__tags">
            <span class="hero__tag hero__tag--accent">编辑精选</span>
            <span v-if="current.year" class="hero__tag">{{ current.year }}</span>
            <span v-if="current.cName" class="hero__tag">{{ current.cName }}</span>
          </div>

          <h1 class="display-xl hero__title">{{ current.name }}</h1>
          <p class="hero__alias">{{ aliasLine }}</p>
          <p class="hero__desc line-2">{{ current.remark || '精彩内容, 敬请观看' }}</p>

          <div class="hero__actions">
            <RouterLink class="btn btn-primary" :to="{ path: '/vod/play', query: { id: String(current.mid), sid: 0, ep: 0 } }">
              <span class="hero__play-orb">
                <svg viewBox="0 0 24 24" width="11" height="11" aria-hidden="true">
                  <path fill="currentColor" d="M9 6.5l9 5.5-9 5.5z"/>
                </svg>
              </span>
              立即观看
            </RouterLink>
            <RouterLink class="btn btn-ghost" :to="{ path: '/vod/detail', query: { id: String(current.mid) } }">
              <svg viewBox="0 0 24 24" width="15" height="15" aria-hidden="true">
                <circle cx="12" cy="12" r="9" fill="none" stroke="currentColor" stroke-width="1.6"/>
                <path fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" d="M12 10.8v5.4M12 7.9v.1"/>
              </svg>
              详细信息
            </RouterLink>
            <span v-if="current.remark" class="hero__note">{{ current.remark }}</span>
          </div>
        </div>

        <div v-if="banners.length > 1" class="hero__thumbs">
          <button
              v-for="(b, i) in banners"
              :key="b.id || i"
              type="button"
              class="hero__thumb"
              :class="{ 'is-active': i === active }"
              :aria-label="b.name"
              @click="select(i)"
          >
            <img :src="b.poster || b.picture" :alt="b.name" @error="onImgError"/>
          </button>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

const props = withDefaults(defineProps<{
  banners: Record<string, any>[]
  interval?: number
}>(), {
  interval: 6000
})

const active = ref(0)
const paused = ref(false)
let timer: ReturnType<typeof setInterval> | null = null

const current = computed(() => props.banners[active.value])

const aliasLine = computed(() => {
  const c = current.value
  if (!c) return ''
  return [c.name, c.alias || c.enName].filter(Boolean).join(' / ')
})

const select = (i: number) => {
  active.value = i
  restart()
}

const next = () => {
  if (props.banners.length <= 1) return
  active.value = (active.value + 1) % props.banners.length
}

const start = () => {
  stop()
  timer = setInterval(() => {
    if (!paused.value) next()
  }, props.interval)
}

const stop = () => {
  if (timer) clearInterval(timer)
  timer = null
}

const restart = () => start()

const onImgError = (e: Event) => {
  const el = e.target as HTMLImageElement
  el.style.opacity = '0'
}

watch(() => props.banners, () => {
  active.value = 0
  start()
}, { deep: true })

onMounted(start)
onBeforeUnmount(stop)
</script>

<style scoped>
.hero {
  margin-top: -.1rem;
}

.hero__stage {
  position: relative;
  width: 100%;
  height: min(80vh, 800px);
  min-height: 440px;
  overflow: hidden;
}

.hero__slide {
  position: absolute;
  inset: 0;
}

.hero__slide--empty {
  background: linear-gradient(140deg, var(--surface-2), var(--surface-3));
}

.hero__bg {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: opacity .6s var(--ease);
}

/* 顶部渐隐: 首页顶栏透明时保证导航文字可读 */
.hero__stage::before {
  content: "";
  position: absolute;
  inset: 0 0 auto 0;
  z-index: 1;
  height: 180px;
  background: linear-gradient(to bottom, rgb(250 247 241 / .72), rgb(250 247 241 / 0));
  pointer-events: none;
}

[data-mode="dark"] .hero__stage::before {
  background: linear-gradient(to bottom, rgb(9 8 7 / .72), rgb(9 8 7 / 0));
}

.hero__fade {
  position: absolute;
  inset: auto 0 0 0;
  height: 55%;
  background: linear-gradient(to bottom, rgb(250 247 241 / 0), var(--bg) 88%);
  pointer-events: none;
}

[data-mode="dark"] .hero__fade {
  background: linear-gradient(to bottom, rgb(9 8 7 / 0), var(--bg) 88%);
}

.hero__content {
  position: absolute;
  inset: auto 0 0 0;
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 2rem;
  padding-bottom: clamp(1.5rem, 4vw, 3rem);
}

.hero__info {
  max-width: min(620px, 62%);
}

.hero__tags {
  display: flex;
  flex-wrap: wrap;
  gap: .4rem;
  margin-bottom: .9rem;
}

.hero__tag {
  display: inline-flex;
  align-items: center;
  height: 24px;
  padding: 0 .6rem;
  font-size: 12px;
  color: var(--fg-muted);
  border-radius: var(--r-full);
  border: 1px solid var(--line-strong);
  background: rgb(255 253 249 / .5);
  backdrop-filter: blur(6px);
}

.hero__tag--accent {
  color: var(--accent);
  border-color: rgb(var(--glow-rgb) / .55);
}

.hero__title {
  color: var(--fg);
  text-shadow: 0 2px 24px rgb(250 247 241 / .55);
}

[data-mode="dark"] .hero__title {
  text-shadow: 0 2px 24px rgb(0 0 0 / .55);
}

.hero__alias {
  margin-top: .5rem;
  font-size: 15px;
  color: var(--fg-muted);
}

.hero__desc {
  margin-top: .55rem;
  font-size: 15px;
  color: var(--fg-subtle);
  max-width: 34rem;
}

.hero__actions {
  display: flex;
  align-items: center;
  gap: .75rem;
  margin-top: 1.4rem;
  flex-wrap: wrap;
}

.hero__play-orb {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  margin-left: -.35rem;
  border-radius: var(--r-full);
  background: var(--accent-ink);
  color: var(--accent);
}

.hero__note {
  font-size: 13px;
  color: var(--fg-subtle);
}

.hero__thumbs {
  display: flex;
  align-items: center;
  gap: .45rem;
  padding-bottom: .25rem;
}

.hero__thumb {
  width: 64px;
  height: 40px;
  border-radius: 8px;
  overflow: hidden;
  border: 1px solid transparent;
  opacity: .6;
  transition: all .25s var(--ease);
  background: var(--surface-2);
}

.hero__thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.hero__thumb:hover {
  opacity: 1;
}

.hero__thumb.is-active {
  width: 88px;
  opacity: 1;
  border-color: var(--accent);
  box-shadow: 0 0 0 1px rgb(var(--glow-rgb) / .5);
}

.hero-fade-enter-active,
.hero-fade-leave-active {
  transition: opacity .7s var(--ease);
}

.hero-fade-enter-from,
.hero-fade-leave-to {
  opacity: 0;
}

@media (max-width: 900px) {
  .hero__stage {
    min-height: 380px;
    height: 62vh;
  }

  .hero__content {
    flex-direction: column;
    align-items: flex-start;
    gap: 1rem;
  }

  .hero__info {
    max-width: 100%;
  }

  .hero__title {
    font-size: clamp(1.9rem, 8vw, 2.6rem);
  }

  .hero__thumbs {
    display: none;
  }
}
</style>
