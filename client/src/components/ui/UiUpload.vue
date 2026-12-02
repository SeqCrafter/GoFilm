<template>
  <div
      class="ui-upload"
      :class="{ 'is-drag': dragging, 'ui-upload--drop': drop }"
      @dragover.prevent="dragging = true"
      @dragleave.prevent="dragging = false"
      @drop.prevent="onDrop"
  >
    <input ref="inputRef" class="ui-upload__input" type="file" :accept="accept" :multiple="multiple" @change="onPick"/>
    <div class="ui-upload__trigger" role="button" tabindex="0" @click="inputRef?.click()"
         @keydown.enter.prevent="inputRef?.click()" @keydown.space.prevent="inputRef?.click()">
      <slot>
        <UiButton icon="upload" :loading="loading">上传</UiButton>
      </slot>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import UiButton from './UiButton.vue'

/*
  文件选择, 替代 el-upload: 只负责选文件(点击或拖拽), 每个文件触发一次 file 事件, 上传由页面自行处理
  默认只接受图片
*/
const props = withDefaults(defineProps<{
  accept?: string
  multiple?: boolean
  drop?: boolean
  loading?: boolean
}>(), { accept: 'image/*' })

const emit = defineEmits<{ (e: 'file', f: File): void }>()

const inputRef = ref<HTMLInputElement>()
const dragging = ref(false)

const emitFiles = (files: FileList | null | undefined) => {
  if (!files) return
  const list = Array.from(files)
  ;(props.multiple ? list : list.slice(0, 1)).forEach((f) => emit('file', f))
}

const onPick = (e: Event) => {
  const el = e.target as HTMLInputElement
  emitFiles(el.files)
  // 清空以便重复选择同一个文件
  el.value = ''
}

const onDrop = (e: DragEvent) => {
  dragging.value = false
  emitFiles(e.dataTransfer?.files)
}
</script>

<style scoped>
.ui-upload {
  display: inline-flex;
}

.ui-upload__input {
  display: none;
}

.ui-upload__trigger {
  display: contents;
}

.ui-upload--drop {
  display: flex;
}

.ui-upload--drop .ui-upload__trigger {
  display: flex;
  flex: 1 1 auto;
  cursor: pointer;
}

.ui-upload.is-drag :deep(.drop-zone) {
  border-color: var(--accent);
  color: var(--accent);
  background: rgb(var(--glow-rgb) / .08);
}
</style>
