<template>
  <section class="hero shell" aria-label="精选影片">
    <div class="hero__stage" @mouseenter="paused = true" @mouseleave="paused = false" @focusin="paused = true" @focusout="paused = false">
      <div class="hero__art" aria-hidden="true">
        <div v-for="(b, i) in banners" v-show="i === active" :key="b.id || i" class="hero__slide">
          <img :src="b.poster || b.picture" :data-fallback="b.picture" alt="" @load="onImgLoad" @error="onImgError"/>
        </div>
      </div>
      <div v-if="current" class="hero__info">
        <div class="hero__tags">
          <span class="hero__selection">编辑精选</span>
          <span v-if="current.year">{{ current.year }}</span>
          <span v-if="current.cName">{{ current.cName }}</span>
        </div>
        <h1 class="hero__title">{{ current.name }}</h1>
        <p v-if="aliasLine" class="hero__alias">{{ aliasLine }}</p>
        <p v-if="current.remark" class="hero__desc">{{ current.remark }}</p>
        <div class="hero__actions">
          <RouterLink class="btn btn-primary" :to="{ path: '/vod/play', query: { id: String(current.mid), sid: 0, ep: 0 } }">
            <svg viewBox="0 0 24 24" width="17" height="17" aria-hidden="true"><path fill="currentColor" d="M8 5l11 7-11 7z"/></svg>
            立即观看
          </RouterLink>
          <RouterLink class="btn btn-ghost" :to="{ path: '/vod/detail', query: { id: String(current.mid) } }">查看详情 <span aria-hidden="true">↗</span></RouterLink>
        </div>
      </div>
      <div v-if="banners.length > 1" class="hero__switcher">
        <span class="hero__count">{{ String(active + 1).padStart(2, '0') }} <span>/ {{ String(banners.length).padStart(2, '0') }}</span></span>
        <div class="hero__thumbs" role="group" aria-label="选择精选影片">
          <button v-for="(b, i) in banners" :key="b.id || i" type="button" class="hero__thumb" :class="{ 'is-active': i === active }" :aria-label="b.name" :aria-pressed="i === active" @click="select(i)">
            <img :src="b.poster || b.picture" :data-fallback="b.picture" alt="" @load="onImgLoad" @error="onImgError"/>
          </button>
        </div>
        <button class="hero__pause" type="button" :aria-label="autoPlay ? '暂停轮播' : '继续轮播'" :aria-pressed="!autoPlay" @click="autoPlay = !autoPlay">{{ autoPlay ? 'Ⅱ' : '▶' }}</button>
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
    if (!paused.value && autoPlay.value && !document.hidden && props.banners.length > 1) active.value = (active.value + 1) % props.banners.length
  }, props.interval)
}
const onImgLoad = (e: Event) => { (e.target as HTMLImageElement).style.opacity = '' }
const onImgError = (e: Event) => {
  const img = e.target as HTMLImageElement
  const fallback = img.dataset.fallback
  if (fallback && img.getAttribute('src') !== fallback) { img.src = fallback; return }
  img.style.opacity = '0'
}
watch(() => props.banners, () => { active.value = 0; start() })
onMounted(() => { autoPlay.value = !window.matchMedia('(prefers-reduced-motion: reduce)').matches; start() })
onBeforeUnmount(stop)
</script>

<style scoped>
.hero { padding-top: 96px; }
.hero__stage { position: relative; isolation: isolate; min-height: 300px; display: flex; align-items: center; overflow: hidden; border-radius: var(--r-lg); background: var(--surface); }
.hero__art { position: absolute; inset: 0 0 0 38%; z-index: -1; background: var(--surface-2); }
.hero__slide { position: absolute; inset: 0; }
.hero__slide img { width: 100%; height: 100%; object-fit: cover; object-position: center 35%; }
.hero__art::after { content: ''; position: absolute; inset: 0; background: linear-gradient(90deg, var(--surface) 0%, color-mix(in srgb, var(--surface) 94%, transparent) 8%, color-mix(in srgb, var(--surface) 35%, transparent) 38%, transparent 65%); }
.hero__info { width: 55%; padding: 32px 40px 72px; }
.hero__tags { display: flex; align-items: center; flex-wrap: wrap; gap: 12px; font-size: 12px; color: var(--fg-muted); margin-bottom: 16px; }
.hero__selection { color: var(--accent); font-weight: 600; }
.hero__selection::before { content: ''; display: inline-block; width: 6px; height: 6px; margin-right: 7px; vertical-align: middle; border-radius: 50%; background: currentColor; }
.hero__title { max-width: 14em; font: 600 clamp(28px, 3vw, 42px)/1.35 var(--font-display); text-wrap: balance; overflow-wrap: anywhere; }
.hero__alias { font-size: 13px; color: var(--fg-subtle); margin-top: 8px; }
.hero__desc { font-size: 14px; color: var(--fg-muted); margin-top: 12px; }
.hero__actions { display: flex; flex-wrap: wrap; gap: 10px; margin-top: 24px; }
.hero__actions .btn-ghost { background: var(--bg-elevated); }
.hero__switcher { position: absolute; inset: auto 24px 18px 40px; display: flex; align-items: center; gap: 16px; }
.hero__count { font-size: 14px; font-weight: 600; font-variant-numeric: tabular-nums; color: var(--fg); }
.hero__count > span { font-size: 12px; font-weight: 400; color: var(--fg-subtle); }
.hero__thumbs { display: flex; gap: 6px; margin-left: auto; }
.hero__thumb { width: 58px; height: 40px; overflow: hidden; border-radius: 6px; border: 2px solid var(--bg-elevated); opacity: .75; transition: opacity .2s var(--ease), border-color .2s var(--ease); }
.hero__thumb img { width: 100%; height: 100%; object-fit: cover; }
.hero__thumb.is-active { opacity: 1; border-color: var(--accent); }
.hero__thumb:hover { opacity: 1; }
.hero__pause { display: grid; place-items: center; width: 40px; height: 40px; border-radius: 50%; background: var(--bg-elevated); color: var(--fg); font-size: 14px; }
@media (max-width: 900px) {
  .hero__stage { min-height: 340px; }
  .hero__info { width: 65%; padding-left: 28px; }
  .hero__switcher { left: 28px; }
}
@media (max-width: 640px) {
  .hero { padding-top: 80px; }
  .hero__stage { min-height: 330px; align-items: flex-end; }
  .hero__art { inset: 0; }
  .hero__art::after { background: linear-gradient(0deg, var(--surface) 0%, color-mix(in srgb, var(--surface) 96%, transparent) 25%, color-mix(in srgb, var(--surface) 78%, transparent) 55%, transparent 100%); }
  .hero__info { width: 100%; padding: 90px 20px 64px; }
  .hero__tags { gap: 8px; margin-bottom: 8px; }
  .hero__title { font-size: 27px; line-height: 1.4; }
  .hero__alias { display: none; }
  .hero__desc { margin-top: 6px; font-size: 13px; }
  .hero__actions { margin-top: 16px; }
  .hero__switcher { inset: auto 16px 10px 20px; gap: 8px; }
  .hero__thumbs { gap: 4px; }
  .hero__thumb { width: 44px; height: 40px; border: 0; background: transparent; border-radius: 0; display: grid; place-items: center; }
  .hero__thumb img { display: none; }
  .hero__thumb::after { content: ''; width: 16px; height: 3px; border-radius: 2px; background: var(--fg-faint); }
  .hero__thumb.is-active::after { background: var(--accent); }
}
@media (max-width: 360px) { .hero__count { display: none; } }
</style>
