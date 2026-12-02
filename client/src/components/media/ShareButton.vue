<template>
  <button class="chip" type="button" @click="share">分享</button>
  <UiDialog v-model="showFallback" title="分享链接" width="520px">
    <p class="share__hint">无法自动分享，请复制下面的站内链接。</p>
    <input ref="urlInput" class="share__url" :value="url" readonly @focus="selectUrl" @click="selectUrl"/>
    <template #footer>
      <button class="btn btn-ghost" type="button" @click="selectUrl">选择链接</button>
      <button class="btn btn-primary" type="button" @click="copy">复制链接</button>
    </template>
  </UiDialog>
</template>
<script setup lang="ts">
import { ref } from 'vue'
import UiDialog from '@/components/ui/UiDialog.vue'
import { toast } from '@/utils/toast'
const props = defineProps<{ url: string; title?: string }>()
const showFallback = ref(false)
const urlInput = ref<HTMLInputElement>()
const selectUrl = () => { urlInput.value?.focus(); urlInput.value?.select() }
const copy = async () => {
  try { await navigator.clipboard.writeText(props.url); toast.success('链接已复制'); showFallback.value = false }
  catch { selectUrl(); toast.info('请手动复制已选中的链接') }
}
const share = async () => {
  if (navigator.share) {
    try { await navigator.share({ title: props.title || '分享影片', url: props.url }); return }
    catch (error) { if ((error as DOMException)?.name === 'AbortError') return }
  }
  try { await navigator.clipboard.writeText(props.url); toast.success('链接已复制') }
  catch { showFallback.value = true }
}
</script>
<style scoped>
.share__hint { margin: 0 0 .8rem; color: var(--fg-muted); font-size: 13px; }
.share__url { width: 100%; height: 42px; padding: 0 .8rem; border: 1px solid var(--line); border-radius: var(--r-sm); color: var(--fg); background: var(--surface); }
</style>
