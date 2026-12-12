<template>
  <div
      ref="triggerRef"
      v-bind="$attrs"
      class="ui-control ui-select"
      :class="{ 'is-focus': open, 'is-disabled': disabled, 'ui-select--sm': size === 'sm' }"
      role="combobox"
      :aria-label="ariaLabel"
      :aria-expanded="open"
      :tabindex="disabled || searchable ? -1 : 0"
      @click="toggle"
      @keydown="onKey"
  >
    <div class="ui-select__value">
      <template v-if="multiple && selectedItems.length">
        <span v-for="it in selectedItems.slice(0, maxTags)" :key="String(valueOf(it))" class="ui-select__chip">
          {{ labelOf(it) }}
          <button type="button" class="ui-select__chip-x" aria-label="移除" @click.stop="pick(it)">×</button>
        </span>
        <span v-if="selectedItems.length > maxTags" class="ui-select__chip" :title="restLabels">
          +{{ selectedItems.length - maxTags }}
        </span>
      </template>
      <input
          v-if="searchable"
          ref="inputRef"
          v-model="query"
          class="ui-control__native"
          :aria-label="ariaLabel"
          :placeholder="inputPlaceholder"
          :disabled="disabled"
          @focus="openMenu"
          @keydown="onKey"
      />
      <span v-else-if="!multiple && selectedItems.length" class="ui-select__text">{{ labelOf(selectedItems[0]) }}</span>
      <span v-else-if="!multiple || !selectedItems.length" class="ui-select__placeholder">{{ placeholder }}</span>
    </div>
    <button v-if="clearable && hasValue && !disabled" type="button" class="ui-control__affix ui-control__affix--btn"
            aria-label="清空" @click.stop="clear">
      <UiIcon name="close" :size="13"/>
    </button>
    <span v-if="loading" class="ui-btn__spin ui-select__spin"/>
    <UiIcon v-else class="ui-control__affix ui-select__arrow" :class="{ 'is-open': open }" name="chevron-down" :size="14"/>
  </div>

  <Teleport to="body">
    <div v-if="open" ref="menuRef" class="ui-popper" :style="menuStyle" role="listbox" @mousedown.prevent>
      <div v-if="loading" class="ui-popper__empty">加载中…</div>
      <template v-else-if="filtered.length">
        <button
            v-for="(it, i) in filtered"
            :key="String(valueOf(it))"
            type="button"
            class="ui-popper__item"
            :class="{ 'is-selected': isSelected(it), 'is-hover': i === hover }"
            :disabled="it.disabled"
            role="option"
            :aria-selected="isSelected(it)"
            @mouseenter="hover = i"
            @click="pick(it)"
        >
          <span class="line-1">{{ labelOf(it) }}</span>
          <UiIcon v-if="isSelected(it)" name="check" :size="14"/>
        </button>
      </template>
      <div v-else class="ui-popper__empty">{{ remote && !query ? '请输入关键字搜索' : '无匹配数据' }}</div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import UiIcon from './UiIcon.vue'

// 下拉菜单通过 Teleport 渲染，外部属性应落在 combobox 触发器上。
defineOptions({ inheritAttrs: false })

/*
  下拉选择: 单选/多选, 本地筛选(filterable), 远程搜索(remote, 防抖后触发 search 事件)
  浮层传送到 body 并按触发器位置 fixed 定位, 放在表格单元格或弹窗内也不会被裁切
*/
const props = withDefaults(defineProps<{
  modelValue: any
  ariaLabel?: string
  options: any[]
  labelKey?: string
  valueKey?: string
  multiple?: boolean
  placeholder?: string
  filterable?: boolean
  remote?: boolean
  loading?: boolean
  clearable?: boolean
  disabled?: boolean
  size?: 'sm' | 'md'
  maxTags?: number
  emptyValue?: any
}>(), {
  labelKey: 'label',
  valueKey: 'value',
  placeholder: '请选择',
  size: 'md',
  maxTags: 2,
  emptyValue: '',
})

const emit = defineEmits<{
  (e: 'update:modelValue', v: any): void
  (e: 'change', v: any): void
  (e: 'search', q: string): void
}>()

const triggerRef = ref<HTMLElement>()
const menuRef = ref<HTMLElement>()
const inputRef = ref<HTMLInputElement>()
const open = ref(false)
const query = ref('')
const hover = ref(-1)
const menuStyle = ref<Record<string, string>>({})

const searchable = computed(() => props.filterable || props.remote)
const labelOf = (it: any) => String(it?.[props.labelKey] ?? '')
const valueOf = (it: any) => it?.[props.valueKey]

const values = computed<any[]>(() => {
  if (props.multiple) return Array.isArray(props.modelValue) ? props.modelValue : []
  return props.modelValue === undefined || props.modelValue === null || props.modelValue === props.emptyValue ? [] : [props.modelValue]
})
const hasValue = computed(() => values.value.length > 0)
const isSelected = (it: any) => values.value.some((v) => v === valueOf(it))

// 远程模式下当前选中项可能已不在 options 里, 缓存一份已选项用于回显
const known = new Map<any, any>()
watch(() => props.options, (list) => (list || []).forEach((it) => known.set(valueOf(it), it)), { immediate: true })
const selectedItems = computed(() => values.value.map((v) => known.get(v)).filter(Boolean))
const restLabels = computed(() => selectedItems.value.slice(props.maxTags).map(labelOf).join('、'))

const inputPlaceholder = computed(() => {
  if (props.multiple && selectedItems.value.length) return ''
  if (!props.multiple && selectedItems.value.length && !open.value) return labelOf(selectedItems.value[0])
  return props.placeholder
})

const filtered = computed(() => {
  const list = props.options || []
  if (props.remote || !props.filterable || !query.value) return list
  const q = query.value.toLowerCase()
  return list.filter((it) => labelOf(it).toLowerCase().includes(q))
})

let searchTimer: ReturnType<typeof setTimeout> | null = null
watch(query, (q) => {
  if (!props.remote) return
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => emit('search', q.trim()), 350)
  hover.value = -1
})

const place = () => {
  const el = triggerRef.value
  if (!el) return
  const r = el.getBoundingClientRect()
  const below = window.innerHeight - r.bottom
  const style: Record<string, string> = {
    left: `${Math.max(8, r.left)}px`,
    minWidth: `${r.width}px`,
    maxWidth: `${Math.max(r.width, 320)}px`,
  }
  if (below < 220 && r.top > below) style.bottom = `${window.innerHeight - r.top + 4}px`
  else style.top = `${r.bottom + 4}px`
  menuStyle.value = style
}

const onOutside = (e: Event) => {
  const t = e.target as Node
  if (triggerRef.value?.contains(t) || menuRef.value?.contains(t)) return
  closeMenu()
}
const onScroll = (e: Event) => {
  if (menuRef.value && menuRef.value.contains(e.target as Node)) return
  place()
}

const openMenu = () => {
  if (open.value || props.disabled) return
  open.value = true
  hover.value = Math.max(0, filtered.value.findIndex(isSelected))
  place()
  document.addEventListener('mousedown', onOutside, true)
  window.addEventListener('scroll', onScroll, true)
  window.addEventListener('resize', place)
}

const closeMenu = () => {
  if (!open.value) return
  open.value = false
  query.value = ''
  document.removeEventListener('mousedown', onOutside, true)
  window.removeEventListener('scroll', onScroll, true)
  window.removeEventListener('resize', place)
}

const toggle = () => {
  if (props.disabled) return
  if (searchable.value) {
    openMenu()
    nextTick(() => inputRef.value?.focus())
    return
  }
  open.value ? closeMenu() : openMenu()
}

const update = (v: any) => {
  emit('update:modelValue', v)
  emit('change', v)
}

const pick = (it: any) => {
  if (!it || it.disabled) return
  const v = valueOf(it)
  known.set(v, it)
  if (props.multiple) {
    const list = [...values.value]
    const i = list.indexOf(v)
    i >= 0 ? list.splice(i, 1) : list.push(v)
    update(list)
    query.value = ''
    nextTick(place)
  } else {
    update(v)
    closeMenu()
  }
}

const clear = () => update(props.multiple ? [] : props.emptyValue)

const onKey = (e: KeyboardEvent) => {
  if (props.disabled) return
  const n = filtered.value.length
  switch (e.key) {
    case 'ArrowDown':
      e.preventDefault()
      if (!open.value) return openMenu()
      hover.value = n ? (hover.value + 1) % n : -1
      break
    case 'ArrowUp':
      e.preventDefault()
      if (!open.value) return openMenu()
      hover.value = n ? (hover.value - 1 + n) % n : -1
      break
    case 'Enter':
      e.preventDefault()
      if (!open.value) return openMenu()
      if (hover.value >= 0) pick(filtered.value[hover.value])
      break
    case 'Escape':
      if (open.value) {
        e.stopPropagation()
        closeMenu()
      }
      break
    case 'Tab':
      closeMenu()
      break
  }
  // 输入框和外层都绑定了 keydown, 避免同一次按键处理两遍
  e.stopPropagation()
}

onBeforeUnmount(closeMenu)
</script>

<style scoped>
.ui-select {
  position: relative;
  cursor: pointer;
  user-select: none;
  outline: none;
}

.ui-select--sm {
  min-height: 30px;
  font-size: 12.5px;
}

/* 可搜索下拉内嵌的输入框不能撑高控件, 否则会比 UiInput/UiButton 高出一截 */
.ui-select__value {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: .3rem;
  flex: 1 1 auto;
  min-width: 0;
  min-height: 34px;
  padding: 2px 0;
}

.ui-select__value .ui-control__native {
  height: 30px;
}

.ui-select--sm .ui-select__value {
  min-height: 28px;
}

.ui-select--sm .ui-select__value .ui-control__native {
  height: 24px;
}

.ui-select__text {
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.ui-select__placeholder {
  color: var(--fg-faint);
}

.ui-select__chip {
  display: inline-flex;
  align-items: center;
  gap: .2rem;
  max-width: 140px;
  height: 22px;
  padding: 0 .3rem 0 .55rem;
  font-size: 12px;
  color: var(--accent);
  border-radius: var(--r-full);
  background: rgb(var(--glow-rgb) / .14);
  white-space: nowrap;
}

.ui-select__chip-x {
  width: 16px;
  height: 16px;
  line-height: 16px;
  border-radius: 50%;
}

.ui-select__chip-x:hover {
  background: rgb(var(--glow-rgb) / .25);
}

.ui-select__arrow {
  transition: transform .2s var(--ease);
}

.ui-select__arrow.is-open {
  transform: rotate(180deg);
}

.ui-select__spin {
  color: var(--fg-faint);
}
</style>
