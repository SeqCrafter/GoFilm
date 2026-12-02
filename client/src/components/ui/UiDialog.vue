<template>
  <Teleport to="body">
    <Transition name="ui-dialog">
      <div v-if="modelValue" class="ui-dialog" :style="{ zIndex }" @mousedown.self="onMaskDown" @mouseup.self="onMaskUp">
        <section ref="boxRef" class="ui-dialog__box" :style="{ width }" role="dialog" aria-modal="true"
                 :aria-label="title" tabindex="-1">
          <header class="ui-dialog__head">
            <h3 class="ui-dialog__title">{{ title }}</h3>
            <button type="button" class="ui-dialog__close" aria-label="关闭" @click="close">
              <UiIcon name="close" :size="16"/>
            </button>
          </header>
          <div class="ui-dialog__body">
            <slot/>
          </div>
          <footer v-if="$slots.footer" class="ui-dialog__foot">
            <slot name="footer"/>
          </footer>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import UiIcon from './UiIcon.vue'

/*
  弹窗: v-model 控制显隐, Esc/右上角/点击遮罩关闭, 关闭时触发 close
  多个弹窗叠加时后打开的层级更高, Esc 只关闭最上层
*/
const props = withDefaults(defineProps<{
  modelValue: boolean
  title?: string
  width?: string
  closeOnMask?: boolean
}>(), { title: '', width: '560px', closeOnMask: true })

const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'close'): void
}>()

const boxRef = ref<HTMLElement>()
const zIndex = ref(3000)

// 全局弹窗栈: 记录打开顺序, 用于层级与 Esc 处理
const stack: number[] = ((window as any).__uiDialogStack ||= [])
const seq = ((window as any).__uiDialogSeq ||= { n: 3000 })
const myId = ++seq.n

const close = () => {
  emit('update:modelValue', false)
}

// 只有在遮罩上按下并抬起才算点击遮罩, 避免在输入框里拖选文字到外面时误关
let downOnMask = false
const onMaskDown = () => (downOnMask = true)
const onMaskUp = () => {
  if (downOnMask && props.closeOnMask) close()
  downOnMask = false
}

const onKey = (e: KeyboardEvent) => {
  if (e.key !== 'Escape' || stack[stack.length - 1] !== myId) return
  e.stopPropagation()
  close()
}

let prevFocus: HTMLElement | null = null
const onOpen = () => {
  zIndex.value = ++seq.n
  stack.push(myId)
  prevFocus = document.activeElement as HTMLElement | null
  document.addEventListener('keydown', onKey)
  document.body.style.overflow = 'hidden'
  nextTick(() => boxRef.value?.focus())
}
const onClose = (notify: boolean) => {
  const i = stack.indexOf(myId)
  if (i < 0) return
  stack.splice(i, 1)
  document.removeEventListener('keydown', onKey)
  if (stack.length === 0) document.body.style.overflow = ''
  prevFocus?.focus?.()
  if (notify) emit('close')
}

watch(() => props.modelValue, (v) => (v ? onOpen() : onClose(true)), { immediate: true })
onBeforeUnmount(() => onClose(false))
</script>

<style scoped>
.ui-dialog {
  position: fixed;
  inset: 0;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding: 8vh 16px 24px;
  overflow-y: auto;
  background: rgb(28 24 20 / .42);
}

.ui-dialog__box {
  max-width: 100%;
  border-radius: var(--r-lg);
  border: 1px solid var(--line);
  background: var(--bg-elevated);
  box-shadow: var(--shadow-lg);
  outline: none;
}

.ui-dialog__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 1.1rem 1.4rem .9rem;
  border-bottom: 1px solid var(--line);
}

.ui-dialog__title {
  font-family: var(--font-display);
  font-size: 18px;
  font-weight: 600;
}

.ui-dialog__close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border-radius: 50%;
  color: var(--fg-subtle);
}

.ui-dialog__close:hover {
  color: var(--accent);
  background: var(--surface-2);
}

.ui-dialog__body {
  padding: 1.2rem 1.4rem;
}

.ui-dialog__foot {
  display: flex;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: .5rem;
  padding: .9rem 1.4rem 1.2rem;
  border-top: 1px solid var(--line);
}

.ui-dialog-enter-active,
.ui-dialog-leave-active {
  transition: opacity .2s var(--ease);
}

.ui-dialog-enter-active .ui-dialog__box,
.ui-dialog-leave-active .ui-dialog__box {
  transition: transform .2s var(--ease);
}

.ui-dialog-enter-from,
.ui-dialog-leave-to {
  opacity: 0;
}

.ui-dialog-enter-from .ui-dialog__box,
.ui-dialog-leave-to .ui-dialog__box {
  transform: translateY(10px) scale(.98);
}

@media (max-width: 640px) {
  .ui-dialog {
    padding-top: 4vh;
  }

  .ui-dialog__head,
  .ui-dialog__body,
  .ui-dialog__foot {
    padding-left: 1rem;
    padding-right: 1rem;
  }
}
</style>
