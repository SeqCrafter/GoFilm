<template>
  <svg class="ui-icon" viewBox="0 0 24 24" :width="size" :height="size" aria-hidden="true"
       fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
    <path v-for="(d, i) in paths" :key="i" :d="d"/>
  </svg>
</template>

<script setup lang="ts">
import { computed } from 'vue'

/*
  线性图标, 替代 @element-plus/icons-vue
  新增图标只需在 ICONS 中追加 path
*/
const ICONS: Record<string, string[]> = {
  plus: ['M12 5v14', 'M5 12h14'],
  edit: ['M4 20h4L19 9l-4-4L4 16z', 'M13.5 6.5l4 4'],
  delete: ['M4 7h16', 'M9 7V4.5h6V7', 'M6.5 7l1 13h9l1-13', 'M10 11v5', 'M14 11v5'],
  refresh: ['M20 11a8 8 0 10-2.3 5.7', 'M20 5v6h-6'],
  link: ['M10 14a4 4 0 005.7 0l3-3a4 4 0 00-5.7-5.7l-1 1', 'M14 10a4 4 0 00-5.7 0l-3 3a4 4 0 005.7 5.7l1-1'],
  upload: ['M12 16V4', 'M7 9l5-5 5 5', 'M4 16v3a1 1 0 001 1h14a1 1 0 001-1v-3'],
  search: ['M11 18a7 7 0 100-14 7 7 0 000 14z', 'M20 20l-4-4'],
  play: ['M8 5.5v13l10.5-6.5z'],
  send: ['M4 12l16-8-6 16-2.5-6.5z', 'M11.5 13.5L20 4'],
  clock: ['M12 21a9 9 0 100-18 9 9 0 000 18z', 'M12 7v5l3 2'],
  zoom: ['M11 18a7 7 0 100-14 7 7 0 000 14z', 'M20 20l-4-4', 'M11 8v6', 'M8 11h6'],
  close: ['M6 6l12 12', 'M18 6L6 18'],
  check: ['M5 12.5l4.2 4.2L19 7'],
  'chevron-down': ['M6 9l6 6 6-6'],
  'chevron-left': ['M15 6l-6 6 6 6'],
  'chevron-right': ['M9 6l6 6-6 6'],
  eye: ['M2.5 12S6 5 12 5s9.5 7 9.5 7-3.5 7-9.5 7-9.5-7-9.5-7z', 'M12 15a3 3 0 100-6 3 3 0 000 6z'],
  'eye-off': ['M3 3l18 18', 'M10.6 5.1A9.7 9.7 0 0112 5c6 0 9.5 7 9.5 7a15 15 0 01-2.6 3.4', 'M6.6 6.6C4 8.3 2.5 12 2.5 12S6 19 12 19c1.6 0 3-.4 4.3-1'],
  warning: ['M12 4l9 16H3z', 'M12 10v4', 'M12 17v.5'],
  broom: ['M14 4l6 6', 'M17 7l-7 7', 'M10 14l-6 6h6l4-4'],
  box: ['M4 8l8-4 8 4v8l-8 4-8-4z', 'M4 8l8 4 8-4', 'M12 12v8'],
  image: ['M4 5h16v14H4z', 'M4 16l5-5 4 4 3-3 4 4', 'M15.5 9.5h.01'],
  lock: ['M6 11h12v9H6z', 'M8.5 11V8a3.5 3.5 0 017 0v3'],
  external: ['M14 4h6v6', 'M20 4l-9 9', 'M18 14v5a1 1 0 01-1 1H5a1 1 0 01-1-1V7a1 1 0 011-1h5'],
  layers: ['M12 4l9 5-9 5-9-5z', 'M3 14l9 5 9-5'],
  database: ['M12 8c4.4 0 8-1.3 8-3s-3.6-3-8-3-8 1.3-8 3 3.6 3 8 3z', 'M4 5v14c0 1.7 3.6 3 8 3s8-1.3 8-3V5', 'M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3'],
  film: ['M4 4h16v16H4z', 'M8 4v16', 'M16 4v16', 'M4 9h4', 'M4 15h4', 'M16 9h4', 'M16 15h4'],
  settings: ['M4 7h10', 'M18 7h2', 'M4 17h2', 'M10 17h10', 'M16 5v4', 'M8 15v4'],
  download: ['M12 4v12', 'M7 11l5 5 5-5', 'M4 20h16'],
  folder: ['M3.5 6.5a1 1 0 011-1h5l2 2.5h8a1 1 0 011 1v9.5a1 1 0 01-1 1h-15a1 1 0 01-1-1z'],
  map: ['M9 4L3.5 6v14L9 18l6 2 5.5-2V4L15 6z', 'M9 4v14', 'M15 6v14'],
  tool: ['M14.7 6.3a1 1 0 000 1.4l1.6 1.6a1 1 0 001.4 0l3.77-3.77a6 6 0 01-7.94 7.94l-6.91 6.91a2.12 2.12 0 01-3-3l6.91-6.91a6 6 0 017.94-7.94z'],
}

const props = withDefaults(defineProps<{ name: string, size?: number | string }>(), { size: 16 })
const paths = computed(() => ICONS[props.name] || [])
</script>

<style scoped>
.ui-icon {
  flex: 0 0 auto;
  display: inline-block;
  vertical-align: middle;
}
</style>
