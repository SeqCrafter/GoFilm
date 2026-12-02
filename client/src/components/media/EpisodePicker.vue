<template>
  <div class="episode-picker" :class="{ 'episode-picker--compact': compact }">
    <div class="episode-picker__tabs" role="tablist" aria-label="播放线路">
      <button v-for="source in sources" :key="source.id" :id="`${pickerId}-source-${source.id}`" class="chip" role="tab" type="button"
              :aria-selected="String(source.id) === String(activeSource)" :aria-controls="`${pickerId}-episodes`"
              :class="{ 'is-active': String(source.id) === String(activeSource) }" @click="$emit('source', source.id)">
        {{ source.name }} <span class="episode-picker__count">{{ source.linkList?.length || 0 }}</span>
      </button>
    </div>
    <div class="episode-picker__tools">
      <input v-model="query" type="search" placeholder="集数" aria-label="搜索集数"/>
      <button class="icon-btn" type="button" :aria-label="descending ? '切换为正序' : '切换为倒序'" :aria-pressed="descending" @click="descending = !descending">⇅</button>
    </div>
    <div :id="`${pickerId}-episodes`" class="episode-picker__grid" role="tabpanel" :aria-labelledby="`${pickerId}-source-${activeSource}`">
      <component :is="mid ? RouterLink : 'button'" v-for="item in visible" :key="item.index"
                 :to="mid ? { path: '/vod/play', query: { id: String(mid), sid: activeSource, ep: item.index } } : undefined"
                 :type="mid ? undefined : 'button'" class="episode-picker__item"
                 :class="{ 'is-active': currentIndex === item.index }" :aria-current="currentIndex === item.index ? 'true' : undefined"
                 @click="!mid && $emit('episode', item.index)">{{ item.episode }}</component>
    </div>
    <p v-if="!visible.length" class="episode-picker__empty">{{ query ? '未找到匹配集数' : '暂无选集信息' }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink } from 'vue-router'
const props = withDefaults(defineProps<{
  sources: any[]
  activeSource: string | number
  currentIndex?: number
  compact?: boolean
  mid?: string | number
  pickerId?: string
}>(), { currentIndex: -1, compact: false, pickerId: 'picker' })
defineEmits<{ source: [id: string | number]; episode: [index: number] }>()
const query = ref('')
const descending = ref(false)
const visible = computed(() => {
  const source = props.sources.find(s => String(s.id) === String(props.activeSource)) || props.sources[0]
  const episodes = (source?.linkList || []).map((episode: any, index: number) => ({ ...episode, index }))
    .filter((episode: any) => String(episode.episode).includes(query.value.trim()))
  return descending.value ? episodes.reverse() : episodes
})
</script>

<style scoped>
.episode-picker { padding: 20px; border-radius: var(--r-md); background: var(--bg-elevated); }
.episode-picker__tabs { display: flex; flex-wrap: wrap; gap: 6px; }
.episode-picker__tabs .chip { min-height: 36px; height: auto; padding-block: 7px; }
.episode-picker__count { margin-left: 6px; font-size: 12px; font-variant-numeric: tabular-nums; }
.episode-picker__tools { display: flex; justify-content: flex-end; align-items: center; gap: 6px; margin: 14px 0; }
.episode-picker__tools input { width: 96px; height: 36px; min-width: 0; padding: 0 13px; border: 1px solid var(--line); border-radius: var(--r-full); background: var(--surface-2); font-size: 16px; }
.episode-picker__tools input::placeholder { color: var(--fg-subtle); }
.episode-picker__tools .icon-btn { width: 28px; height: 36px; }
.episode-picker__grid { display: grid; grid-template-columns: repeat(10, minmax(0, 1fr)); gap: 8px; }
.episode-picker__item { display: flex; align-items: center; justify-content: center; min-width: 0; min-height: 44px; padding: 8px 4px; border: 1px solid transparent; border-radius: 7px; background: var(--surface); color: var(--fg-muted); font-size: 14px; text-align: center; overflow-wrap: anywhere; }
.episode-picker__item:hover { color: var(--accent); border-color: var(--accent); }
.episode-picker__item.is-active { color: var(--accent-ink); border-color: var(--accent); background: var(--accent); box-shadow: var(--shadow-glow); }
.episode-picker__empty { padding: 24px 0; text-align: center; color: var(--fg-faint); }
.episode-picker--compact { padding: 16px; border: 0; border-radius: 0; background: transparent; }
.episode-picker--compact .episode-picker__tabs { flex-wrap: nowrap; overflow-x: auto; }
.episode-picker--compact .episode-picker__tabs .chip { flex-shrink: 0; padding-inline: 12px; font-size: 12px; }
.episode-picker--compact .episode-picker__grid { grid-template-columns: repeat(4, minmax(0, 1fr)); max-height: 465px; overflow-y: auto; scrollbar-gutter: stable; }
.episode-picker--compact .episode-picker__item { font-size: 13px; }
@media (max-width: 1000px) { .episode-picker__grid { grid-template-columns: repeat(6, minmax(0, 1fr)); } }
@media (max-width: 640px) {
  .episode-picker { padding: 16px; }
  .episode-picker__grid { grid-template-columns: repeat(4, minmax(0, 1fr)); }
  .episode-picker__tabs .chip { min-height: 44px; }
  .episode-picker__tools input { height: 44px; }
  .episode-picker__tools .icon-btn { width: 44px; height: 44px; }
}
</style>
