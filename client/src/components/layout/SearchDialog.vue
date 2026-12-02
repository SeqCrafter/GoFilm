<template>
  <Teleport to="body">
    <Transition name="sd">
      <div v-if="open" class="sd-mask" @mousedown.self="close">
        <div class="sd" role="dialog" aria-modal="true" aria-label="搜索">
          <div class="sd__bar">
            <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
              <path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"
                    d="M11 4a7 7 0 100 14 7 7 0 000-14zM17 17l3.5 3.5"/>
            </svg>
            <input
                ref="inputEl"
                v-model="keyword"
                class="sd__input"
                type="search"
                placeholder="搜索影片、剧集、演员…"
                autocomplete="off"
                @keydown.down.prevent="move(1)"
                @keydown.up.prevent="move(-1)"
                @keydown.enter.prevent="enter"
                @keydown.esc.prevent="close"
            />
            <button class="sd__close" type="button" aria-label="关闭搜索" @click="close">
              <svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true">
                <path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" d="M6 6l12 12M18 6 6 18"/>
              </svg>
            </button>
          </div>

          <div class="sd__body">
            <!-- 未输入: 大家都在搜 -->
            <template v-if="!kw">
              <p v-if="hot.length" class="sd__label">
                <svg viewBox="0 0 24 24" width="12" height="12" aria-hidden="true">
                  <path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"
                        d="M12 3c1 3.5 5 5.5 5 10a5 5 0 01-10 0c0-2 1-3.5 2-4.5.3 1.6 1.2 2.5 2 2.5-.6-2.6 0-5.5 1-8z"/>
                </svg>
                大家都在搜
              </p>
              <div v-if="hot.length" class="sd__hot">
                <button
                    v-for="(h, i) in hot"
                    :key="h.id"
                    type="button"
                    class="sd__hot-item"
                    :class="{ 'is-active': active === i }"
                    @mouseenter="active = i"
                    @click="goDetail(h.id)"
                >
                  <span class="sd__rank" :class="{ 'is-top': i < 3 }">{{ i + 1 }}</span>
                  <span class="line-1">{{ h.name }}</span>
                </button>
              </div>
              <p v-else class="sd__empty">输入片名、演员开始搜索</p>
            </template>

            <!-- 输入后: 实时结果 -->
            <template v-else>
              <p v-if="loading && !results.length" class="sd__empty">搜索中…</p>
              <p v-else-if="!results.length" class="sd__empty">未找到与「{{ kw }}」相关的影片</p>
              <button
                  v-for="(m, i) in results"
                  :key="m.id"
                  type="button"
                  class="sd__row"
                  :class="{ 'is-active': active === i }"
                  @mouseenter="active = i"
                  @click="goDetail(m.id)"
              >
                <span class="sd__thumb">
                  <img v-if="m.picture" :src="m.picture" :alt="m.name" loading="lazy" @error="hideImg"/>
                </span>
                <span class="sd__row-body">
                  <span class="sd__row-title line-1">{{ m.name }}</span>
                  <span class="sd__row-meta line-1">{{ metaOf(m) }}</span>
                </span>
                <svg class="sd__arrow" viewBox="0 0 24 24" width="15" height="15" aria-hidden="true">
                  <path fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"
                        stroke-linejoin="round" d="M5 12h14M13 6l6 6-6 6"/>
                </svg>
              </button>
              <button
                  type="button"
                  class="sd__all"
                  :class="{ 'is-active': active === results.length }"
                  @mouseenter="active = results.length"
                  @click="goAll"
              >
                查看「{{ kw }}」的全部结果
                <svg viewBox="0 0 24 24" width="15" height="15" aria-hidden="true">
                  <path fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"
                        stroke-linejoin="round" d="M5 12h14M13 6l6 6-6 6"/>
                </svg>
              </button>
            </template>
          </div>

          <div class="sd__foot">
            <span><kbd>↑↓</kbd>选择</span>
            <span><kbd>Enter</kbd>打开</span>
            <span><kbd>Esc</kbd>关闭</span>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

const props = defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: boolean): void }>()

const router = useRouter()
const open = computed(() => props.modelValue)
const inputEl = ref<HTMLInputElement | null>(null)
const keyword = ref('')
const kw = computed(() => keyword.value.trim())
const results = ref<any[]>([])
const hot = ref<any[]>([])
const loading = ref(false)
const active = ref(-1)

let timer: ReturnType<typeof setTimeout> | null = null
let seq = 0

const close = () => emit('update:modelValue', false)

const metaOf = (m: any) =>
    [String(m.year ?? '').slice(0, 4), m.remarks].filter((s) => s && s !== '0').join(' · ')

const hideImg = (e: Event) => ((e.target as HTMLImageElement).style.opacity = '0')

// 静默请求: 搜索无结果时后端返回失败码, 不弹 toast、不显示顶部进度条
const quietGet = (url: string, params: any) =>
    fetch(`/api${url}?${new URLSearchParams(params)}`).then((r) => r.json()).catch(() => null)

const loadHot = () => {
  if (hot.value.length) return
  quietGet('/rank/top', { period: 'week', limit: '10' }).then((resp: any) => {
    if (resp?.code === 0) hot.value = (resp.data?.list || []).slice(0, 10)
  })
}

const search = (word: string) => {
  const id = ++seq
  loading.value = true
  quietGet('/searchFilm', { keyword: word, current: '1' }).then((resp: any) => {
    if (id !== seq) return
    loading.value = false
    results.value = resp?.code === 0 ? (resp.data?.list || []).slice(0, 6) : []
    active.value = results.value.length ? 0 : -1
  })
}

watch(kw, (v) => {
  if (timer) clearTimeout(timer)
  active.value = -1
  if (!v) {
    results.value = []
    loading.value = false
    return
  }
  timer = setTimeout(() => search(v), 220)
})

const listLength = () => (kw.value ? results.value.length + 1 : hot.value.length)

const move = (step: number) => {
  const n = listLength()
  if (!n) return
  active.value = (active.value + step + n) % n
}

const goDetail = (id: number) => {
  close()
  router.push({ path: '/vod/detail', query: { id: String(id) } })
}

const goAll = () => {
  if (!kw.value) return
  close()
  router.push({ path: '/search', query: { search: kw.value } })
}

const enter = () => {
  if (!kw.value) {
    const h = hot.value[active.value]
    if (h) goDetail(h.id)
    return
  }
  const m = results.value[active.value]
  if (m) goDetail(m.id)
  else goAll()
}

watch(open, (v) => {
  document.documentElement.style.overflow = v ? 'hidden' : ''
  if (v) {
    keyword.value = ''
    active.value = -1
    loadHot()
    nextTick(() => inputEl.value?.focus())
  }
})

onBeforeUnmount(() => {
  document.documentElement.style.overflow = ''
})

</script>

<style scoped>
.sd-mask {
  position: fixed;
  inset: 0;
  z-index: 120;
  display: flex;
  justify-content: center;
  align-items: flex-start;
  padding: clamp(3rem, 9vh, 6rem) 1rem 1rem;
  background: rgb(28 24 20 / .42);
  backdrop-filter: blur(4px) saturate(120%);
}

.sd {
  display: flex;
  flex-direction: column;
  width: min(640px, 100%);
  max-height: min(620px, calc(100vh - 8rem));
  overflow: hidden;
  border-radius: var(--r-xl);
  background: var(--bg);
  box-shadow: inset 0 0 0 1px var(--line), 0 30px 80px -30px rgb(var(--shadow-color) / .6);
}

.sd__bar {
  display: flex;
  align-items: center;
  gap: .75rem;
  height: 62px;
  padding: 0 1rem 0 1.15rem;
  color: var(--fg-subtle);
  border-bottom: 1px solid var(--line);
}

.sd__input {
  flex: 1 1 auto;
  min-width: 0;
  height: 100%;
  border: none;
  outline: none;
  background: transparent;
  font-size: 17px;
  color: var(--fg);
}

.sd__input::placeholder {
  color: var(--fg-subtle);
}

.sd__input::-webkit-search-cancel-button {
  display: none;
}

.sd__close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  border-radius: var(--r-full);
  color: var(--fg-subtle);
}

.sd__close:hover {
  background: var(--surface-2);
  color: var(--fg);
}

.sd__body {
  flex: 1 1 auto;
  overflow-y: auto;
  padding: .5rem;
}

.sd__label {
  display: flex;
  align-items: center;
  gap: .35rem;
  padding: .75rem .7rem .4rem;
  font-size: 12px;
  color: var(--fg-subtle);
}

.sd__hot {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: .1rem 1rem;
  padding-bottom: .5rem;
}

.sd__hot-item {
  display: flex;
  align-items: center;
  gap: .85rem;
  height: 38px;
  padding: 0 .75rem;
  font-size: 14px;
  color: var(--fg-muted);
  text-align: left;
  border-radius: var(--r-sm);
}

.sd__hot-item.is-active {
  background: var(--surface-2);
  color: var(--fg);
}

.sd__rank {
  flex: 0 0 1.4rem;
  font-family: var(--font-display);
  font-size: 14px;
  text-align: center;
  color: var(--fg-subtle);
}

.sd__rank.is-top {
  color: var(--accent);
}

.sd__empty {
  padding: 2rem 1rem;
  font-size: 13.5px;
  text-align: center;
  color: var(--fg-subtle);
}

.sd__row {
  display: flex;
  align-items: center;
  gap: .75rem;
  width: 100%;
  padding: .55rem .6rem;
  text-align: left;
  border-radius: var(--r-md);
}

.sd__row.is-active {
  background: var(--surface-2);
}

.sd__thumb {
  flex: 0 0 auto;
  width: 34px;
  height: 46px;
  overflow: hidden;
  border-radius: 6px;
  background: var(--surface-2);
}

.sd__thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.sd__row-body {
  display: flex;
  flex-direction: column;
  gap: .15rem;
  flex: 1 1 auto;
  min-width: 0;
}

.sd__row-title {
  font-size: 14px;
  color: var(--fg);
}

.sd__row-meta {
  font-size: 12px;
  color: var(--fg-subtle);
}

.sd__arrow {
  flex: 0 0 auto;
  color: var(--fg-subtle);
}

.sd__all {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  height: 44px;
  margin-top: .2rem;
  padding: 0 .75rem;
  font-size: 13.5px;
  color: var(--accent);
  border-radius: var(--r-md);
}

.sd__all.is-active {
  background: var(--surface-2);
}

.sd__foot {
  display: flex;
  gap: 1rem;
  padding: .65rem 1.1rem;
  font-size: 11.5px;
  color: var(--fg-subtle);
  border-top: 1px solid var(--line);
}

.sd__foot span {
  display: inline-flex;
  align-items: center;
  gap: .35rem;
}

.sd__foot kbd {
  padding: 1px 6px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 10.5px;
  border-radius: 5px;
  background: var(--surface-2);
  color: var(--fg-muted);
}

.sd-enter-active,
.sd-leave-active {
  transition: opacity .2s var(--ease);
}

.sd-enter-active .sd,
.sd-leave-active .sd {
  transition: transform .25s var(--ease);
}

.sd-enter-from,
.sd-leave-to {
  opacity: 0;
}

.sd-enter-from .sd,
.sd-leave-to .sd {
  transform: translateY(-10px) scale(.98);
}

@media (max-width: 640px) {
  .sd-mask {
    padding-top: 1rem;
  }

  .sd__hot {
    grid-template-columns: 1fr;
  }

  .sd__foot {
    display: none;
  }
}
</style>
