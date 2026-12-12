<template>
  <!-- 第三方脚本只在独立的 opaque origin 中执行，禁止添加 allow-same-origin。 -->
  <iframe v-if="html" ref="frame" sandbox="allow-scripts" :srcdoc="html" class="share-frame"
          title="巨量播放器" allow="autoplay *; fullscreen *; picture-in-picture *" allowfullscreen/>
  <div v-else class="share-status" role="status">
    <span v-if="!failed">正在加载播放器…</span>
    <button v-else class="chip" type="button" @click="retry++">播放页加载失败，点击重试</button>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { authState } from '@/utils/token'
import { juliangProgress, loadJuliangShare } from '@/utils/juliangPlayer'

const props = defineProps<{ source: string; resumeSeconds: number }>()
const emit = defineEmits<{ progress: [value: { progress: number; duration: number }] }>()
const frame = ref<HTMLIFrameElement>()
const html = ref('')
const failed = ref(false)
const retry = ref(0)

watch([() => props.source, () => authState.user?.id, retry], async ([source, userId], _, onCleanup) => {
  html.value = ''
  failed.value = false
  const controller = new AbortController()
  const timer = window.setTimeout(() => controller.abort(), 15000)
  const progress = juliangProgress(source, userId)
  const receive = (event: MessageEvent) => {
    const update = progress.receive(event, frame.value?.contentWindow)
    if (update) emit('progress', update)
  }
  window.addEventListener('message', receive)
  window.addEventListener('pagehide', progress.flush)
  document.addEventListener('visibilitychange', progress.flush)
  let stale = false
  onCleanup(() => {
    window.removeEventListener('message', receive)
    window.removeEventListener('pagehide', progress.flush)
    document.removeEventListener('visibilitychange', progress.flush)
    progress.flush()
    stale = true
    controller.abort()
    clearTimeout(timer)
  })
  try {
    const page = await loadJuliangShare(source, controller.signal, props.resumeSeconds || progress.initial)
    if (!stale) html.value = page
  } catch {
    if (!stale) failed.value = true
  } finally {
    clearTimeout(timer)
  }
}, { immediate: true })
</script>

<style scoped>
.share-frame { display: block; width: 100%; height: 100%; border: 0; }
.share-status { position: absolute; inset: 0; display: grid; place-items: center; color: var(--fg-subtle); }
</style>
