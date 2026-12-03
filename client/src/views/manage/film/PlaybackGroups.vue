<template>
  <div class="play-groups">
    <details v-for="(group, gi) in modelValue" :key="gi" class="play-group" :open="modelValue.length === 1">
      <summary>第 {{ gi + 1 }} 组 · {{ names?.[gi] || (download ? '下载地址' : '未命名播放源') }} · {{ group.length }} 集</summary>
      <div class="play-group__body">
        <div class="admin-toolbar">
          <UiInput v-if="names" :model-value="names[gi]" :aria-label="`第 ${gi + 1} 组播放源名称`"
                   placeholder="播放源名称，如 jlplayer" @update:model-value="setName(gi, String($event))"/>
          <UiButton size="sm" variant="danger" @click="removeGroup(gi)">移除本组</UiButton>
        </div>
        <div class="play-group__items">
          <div v-for="(item, ii) in group" :key="ii" class="play-group__item">
            <UiInput :model-value="item.episode" :aria-label="`第 ${gi + 1} 组第 ${ii + 1} 集名称`" placeholder="集名"
                     @update:model-value="setItem(gi, ii, 'episode', String($event))"/>
            <UiInput :model-value="item.link" :aria-label="`第 ${gi + 1} 组第 ${ii + 1} 集地址`" placeholder="完整 HTTP(S) 地址"
                     @update:model-value="setItem(gi, ii, 'link', String($event))"/>
            <UiButton size="sm" icon="delete" :title="`移除第 ${ii + 1} 集`" @click="removeItem(gi, ii)"/>
          </div>
          <p v-if="!group.length" class="subtle">此组暂无地址，可添加一集或移除本组。</p>
        </div>
        <UiButton size="sm" icon="plus" @click="addItem(gi)">添加一集</UiButton>
      </div>
    </details>
    <UiButton size="sm" icon="plus" @click="addGroup">{{ download ? '添加下载组' : '添加播放组' }}</UiButton>
  </div>
</template>

<script setup lang="ts">
import { UiButton, UiInput } from '@/components/ui'
export type PlayItem = { episode: string, link: string }
const props = defineProps<{ modelValue: PlayItem[][], names?: string[], download?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [PlayItem[][]], 'update:names': [string[]] }>()
const copy = () => props.modelValue.map((g) => g.map((i) => ({ ...i })))
const setName = (gi: number, value: string) => {
  const names = [...(props.names || [])]
  names[gi] = value
  emit('update:names', names)
}
const setItem = (gi: number, ii: number, key: keyof PlayItem, value: string) => {
  const groups = copy()
  groups[gi][ii][key] = value
  emit('update:modelValue', groups)
}
const addItem = (gi: number) => {
  const groups = copy()
  groups[gi].push({ episode: `第${groups[gi].length + 1}集`, link: '' })
  emit('update:modelValue', groups)
}
const removeItem = (gi: number, ii: number) => {
  const groups = copy()
  groups[gi].splice(ii, 1)
  emit('update:modelValue', groups)
}
const addGroup = () => {
  emit('update:modelValue', [...copy(), [{ episode: '第1集', link: '' }]])
  if (props.names) emit('update:names', [...props.names, ''])
}
const removeGroup = (gi: number) => {
  const groups = copy()
  groups.splice(gi, 1)
  emit('update:modelValue', groups)
  if (props.names) emit('update:names', props.names.filter((_, i) => i !== gi))
}
</script>

<style scoped>
.play-groups { display: grid; gap: .75rem; width: 100%; }
.play-group summary { cursor: pointer; font-weight: 500; color: var(--fg); padding: .5rem 0; }
.play-group__body { display: grid; gap: .75rem; }
.play-group__items { max-height: 360px; overflow-y: auto; display: grid; gap: .5rem; padding: 2px; }
.play-group__item { display: grid; grid-template-columns: minmax(90px, 1fr) minmax(160px, 3fr) auto; gap: .5rem; }
@media (max-width: 600px) {
  .play-group__item { grid-template-columns: minmax(0, 1fr) auto; }
  .play-group__item > :nth-child(2) { grid-column: 1; grid-row: 2; }
  .play-group__item > :nth-child(3) { grid-column: 2; grid-row: 1 / 3; }
}
</style>
