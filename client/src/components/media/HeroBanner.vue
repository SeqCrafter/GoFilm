<template>
  <section class="hero shell" aria-label="精选影片">
    <div class="hero__stage" @mouseenter="paused = true" @mouseleave="paused = false" @focusin="paused = true" @focusout="paused = false">
      <div class="hero__art" aria-hidden="true">
        <div v-for="(b, i) in banners" v-show="i === active" :key="b.id || i" class="hero__slide">
          <img v-if="b.poster || b.picture" :src="b.poster || b.picture" :data-fallback="b.picture" alt="" @load="onImgLoad" @error="onImgError"/>
        </div>
      </div>
      <div v-if="current" class="hero__info">
        <div class="hero__tags">
          <span class="hero__selection">精选影片</span>
          <span v-if="current.year">{{ current.year }}</span>
          <span v-if="current.cName" class="line-1">{{ current.cName }}</span>
        </div>
        <h1 class="hero__title line-2">{{ current.name }}</h1>
        <p v-if="aliasLine" class="hero__alias line-1">{{ aliasLine }}</p>
        <p v-if="current.remark && current.remark !== aliasLine" class="hero__desc line-1">{{ current.remark }}</p>
        <div class="hero__actions">
          <RouterLink class="btn btn-primary" :to="{ path: '/vod/play', query: { id: String(current.mid), sid: 0, ep: 0 } }">
            <svg viewBox="0 0 24 24" width="17" height="17" aria-hidden="true"><path fill="currentColor" d="M8 5l11 7-11 7z"/></svg>
            立即观看
          </RouterLink>
          <RouterLink class="btn btn-ghost" :to="{ path: '/vod/detail', query: { id: String(current.mid) } }">查看详情 <span aria-hidden="true">↗</span></RouterLink>
        </div>
      </div>
      <div v-if="banners.length > 1" class="hero__switcher">
        <span class="hero__count" aria-hidden="true">{{ String(active + 1).padStart(2, '0') }} <span>/ {{ String(banners.length).padStart(2, '0') }}</span></span>
        <div class="hero__thumbs" role="group" aria-label="选择精选影片">
          <button v-for="(b, i) in banners" :key="b.id || i" type="button" class="hero__thumb" :class="{ 'is-active': i === active }" :aria-label="b.name" :aria-pressed="i === active" @click="select(i)">
            <img v-if="b.poster || b.picture" :src="b.poster || b.picture" :data-fallback="b.picture" alt="" @load="onImgLoad" @error="onImgError"/>
          </button>
        </div>
        <button class="hero__pause" type="button" :aria-label="autoPlay ? '暂停轮播' : '继续轮播'" @click="autoPlay = !autoPlay">{{ autoPlay ? 'Ⅱ' : '▶' }}</button>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

const props = withDefaults(defineProps<{ banners: Record<string, any>[], interval?: number }>(), { interval: 6000 })
const active = ref(0)
const paused = ref(false)
const autoPlay = ref(true)
let timer: ReturnType<typeof setInterval> | null = null
const current = computed(() => props.banners[active.value])
const aliasLine = computed(() => {
  const c = current.value
  const alias = c?.alias || c?.enName
  return alias && alias !== c?.name ? alias : ''
})
const select = (i: number) => { active.value = i; start() }
const stop = () => { if (timer) clearInterval(timer); timer = null }
const start = () => {
  stop()
  timer = setInterval(() => {
    if (!paused.value && autoPlay.value && !document.hidden && props.banners.length > 1) {
      active.value = (active.value + 1) % props.banners.length
    }
  }, props.interval)
}
const onImgLoad = (e: Event) => { (e.target as HTMLImageElement).hidden = false }
const onImgError = (e: Event) => {
  const img = e.target as HTMLImageElement
  const fallback = img.dataset.fallback
  if (fallback && img.getAttribute('src') !== fallback) { img.src = fallback; return }
  img.hidden = true
}
watch(() => props.banners, () => { active.value = 0; start() })
onMounted(() => { autoPlay.value = !window.matchMedia('(prefers-reduced-motion: reduce)').matches; start() })
onBeforeUnmount(stop)
</script>

<style scoped>
.hero {
  padding-top: calc(var(--header-h) + 12px);
}

.hero__stage {
  --hero-bg: var(--bg);
  position: relative;
  isolation: isolate;
  display: grid;
  grid-template-rows: minmax(0, 1fr) auto;
  align-items: center;
  height: 368px;
  overflow: hidden;
  border-radius: var(--r-md);
  color: var(--fg);
  background: var(--hero-bg);
}

.hero__art {
  position: absolute;
  inset: 0;
  z-index: -1;
  background: radial-gradient(ellipse at 75% 35%, #3f352b, var(--hero-bg) 75%);
}

.hero__slide,
.hero__art::after {
  position: absolute;
  inset: 0;
}

.hero__art::after {
  content: '';
  background:
    linear-gradient(0deg, color-mix(in srgb, var(--hero-bg) 90%, transparent), transparent 52%),
    linear-gradient(90deg, var(--hero-bg), color-mix(in srgb, var(--hero-bg) 92%, transparent) 20%, color-mix(in srgb, var(--hero-bg) 56%, transparent) 48%, transparent 80%);
}

.hero__slide img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  object-position: center 35%;
}

.hero__stage img[hidden] {
  display: none;
}

.hero__info {
  width: min(62%, 48rem);
  min-width: 0;
  padding: 10px clamp(1.5rem, 3.4vw, 3rem);
}

.hero__tags {
  display: flex;
  align-items: center;
  gap: 8px 12px;
  margin-bottom: 8px;
  white-space: nowrap;
  font-size: 13px;
  color: var(--fg-muted);
}

.hero__tags > .line-1 {
  min-width: 0;
}

.hero__selection {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  color: var(--accent-strong);
  font-weight: 600;
}

.hero__selection::before {
  content: '';
  width: 16px;
  height: 1px;
  background: currentColor;
}

.hero__title {
  max-width: 14em;
  font: 600 clamp(2.1rem, 4.1vw, 3.4rem)/1.14 var(--font-display);
  text-wrap: balance;
  overflow-wrap: anywhere;
}

.hero__alias,
.hero__desc {
  margin-top: 5px;
  font-size: 14px;
  color: var(--fg-muted);
  overflow-wrap: anywhere;
}

.hero__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 16px;
}

.hero__actions .btn-primary {
  background: var(--accent-strong);
  font-weight: 600;
}

.hero__actions .btn-primary:hover {
  background: var(--accent);
}

.hero__actions .btn-ghost {
  color: var(--fg);
  background: color-mix(in srgb, var(--hero-bg) 66%, transparent);
  border-color: var(--line-strong);
}

.hero__actions .btn-ghost:hover {
  color: var(--accent-strong);
  border-color: var(--accent);
}

.hero__switcher {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
  margin-inline: clamp(1.5rem, 3.4vw, 3rem);
  padding: 6px 0 14px;
}

.hero__count,
.hero__pause {
  flex: 0 0 auto;
  font-size: 14px;
  font-weight: 600;
  color: var(--fg);
}

.hero__count {
  font-variant-numeric: tabular-nums;
}

.hero__count > span {
  font-weight: 400;
  color: var(--fg-muted);
}

.hero__thumbs {
  display: flex;
  gap: 6px;
  min-width: 0;
  margin-left: auto;
  padding: 4px;
  overflow-x: auto;
  scrollbar-width: thin;
}

.hero__thumb,
.hero__pause {
  height: 44px;
  border-radius: var(--r-xs);
  background: var(--surface-2);
  border: 1px solid var(--line-strong);
}

.hero__thumb {
  flex: 0 0 68px;
  overflow: hidden;
  transition: border-color .2s var(--ease);
}

.hero__thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.hero__thumb.is-active,
.hero__thumb:hover,
.hero__pause:hover {
  border-color: var(--accent);
}

.hero__thumb.is-active {
  box-shadow: inset 0 0 0 1px var(--accent);
}

.hero__pause {
  width: 44px;
}

@media (max-width: 640px) {
  .hero__stage {
    height: 320px;
    align-items: end;
  }

  .hero__art {
    inset: 0;
  }

  .hero__art::after {
    background: linear-gradient(0deg, var(--hero-bg) 12%, color-mix(in srgb, var(--hero-bg) 83%, transparent) 66%, color-mix(in srgb, var(--hero-bg) 12%, transparent) 100%);
  }

  .hero__info {
    width: 100%;
    padding: 10px 16px;
  }

  .hero__title {
    font-size: clamp(1.65rem, 7.2vw, 2rem);
  }

  .hero__desc,
  .hero__alias {
    font-size: 13px;
  }

  .hero__actions {
    margin-top: 15px;
  }

  .hero__actions .btn {
    padding-inline: .85rem;
  }

  .hero__switcher {
    gap: 4px;
    margin-inline: 16px;
    padding: 4px 0 8px;
  }

  .hero__thumb {
    display: grid;
    flex-basis: 34px;
    place-items: center;
    background: transparent;
    border: 0;
  }

  .hero__thumb.is-active {
    box-shadow: none;
  }

  .hero__thumb img {
    display: none;
  }

  .hero__thumb::after {
    content: '';
    width: 16px;
    height: 3px;
    border-radius: 2px;
    background: var(--fg-subtle);
  }

  .hero__thumb.is-active::after {
    background: var(--accent-strong);
  }

  .hero__pause {
    background: transparent;
    border-color: transparent;
  }
}
</style>
