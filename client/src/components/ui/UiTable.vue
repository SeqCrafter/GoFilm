<template>
  <div class="ui-table" :class="{ 'is-loading': loading }">
    <div class="ui-table__scroll" :style="{ maxHeight }">
      <table>
        <thead>
        <tr>
          <th
              v-for="col in columns"
              :key="col.key"
              :style="colStyle(col)"
              :class="[`is-${col.align || 'left'}`, { 'is-sortable': col.sortable }]"
              :aria-sort="ariaSort(col)"
              @click="col.sortable && toggleSort(col.key)"
          >
            <span class="ui-table__th">
              {{ col.label }}
              <span v-if="col.sortable" class="ui-table__sort" :class="sortCls(col.key)">
                <i/><i/>
              </span>
            </span>
          </th>
        </tr>
        </thead>
        <tbody>
        <tr v-for="(row, index) in rows" :key="rowKey ? row[rowKey] ?? index : index">
          <td v-for="col in columns" :key="col.key" :class="`is-${col.align || 'left'}`" :data-label="col.label">
            <slot :name="`cell-${col.key}`" :row="row" :index="index">{{ display(row[col.key]) }}</slot>
          </td>
        </tr>
        <tr v-if="!rows.length">
          <td class="ui-table__empty" :colspan="columns.length">{{ loading ? '加载中…' : emptyText }}</td>
        </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import type { UiColumn } from './types'

/*
  数据表格, 替代 el-table
  - columns 描述列; 单元格默认显示 row[key], 自定义内容用具名插槽 #cell-<key>="{ row, index }"
  - sortable 列点击表头在当前页内本地排序(升序 → 降序 → 取消), 与原 el-table 的 sortable 行为一致
*/
const props = withDefaults(defineProps<{
  columns: UiColumn[]
  data: any[]
  rowKey?: string
  loading?: boolean
  emptyText?: string
  maxHeight?: string
}>(), { emptyText: '暂无数据' })

const sortKey = ref('')
const sortDir = ref<'asc' | 'desc' | ''>('')

const toggleSort = (key: string) => {
  if (sortKey.value !== key) {
    sortKey.value = key
    sortDir.value = 'asc'
  } else {
    sortDir.value = sortDir.value === 'asc' ? 'desc' : sortDir.value === 'desc' ? '' : 'asc'
  }
}

const sortCls = (key: string) => (sortKey.value === key && sortDir.value ? `is-${sortDir.value}` : '')
const ariaSort = (col: UiColumn) => {
  if (!col.sortable) return undefined
  if (sortKey.value !== col.key || !sortDir.value) return 'none'
  return sortDir.value === 'asc' ? 'ascending' : 'descending'
}

const compare = (a: any, b: any) => {
  const na = Number(a)
  const nb = Number(b)
  if (!Number.isNaN(na) && !Number.isNaN(nb)) return na - nb
  return String(a ?? '').localeCompare(String(b ?? ''), 'zh')
}

const rows = computed(() => {
  const list = Array.isArray(props.data) ? props.data : []
  if (!sortKey.value || !sortDir.value) return list
  const k = sortKey.value
  const d = sortDir.value === 'asc' ? 1 : -1
  return [...list].sort((a, b) => compare(a[k], b[k]) * d)
})

const colStyle = (col: UiColumn) => ({ width: col.width, minWidth: col.minWidth })
const display = (v: any) => (v === undefined || v === null || v === '' ? '—' : v)
</script>

<style scoped>
.ui-table {
  position: relative;
  border-radius: var(--r-md);
  border: 1px solid var(--line);
  background: var(--bg-elevated);
  overflow: hidden;
}

.ui-table__scroll {
  overflow: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13.5px;
}

th,
td {
  padding: .7rem .85rem;
  text-align: left;
  border-bottom: 1px solid var(--line);
  vertical-align: middle;
}

th {
  position: sticky;
  top: 0;
  z-index: 1;
  font-size: 12px;
  font-weight: 600;
  letter-spacing: .04em;
  white-space: nowrap;
  color: var(--fg-subtle);
  background: var(--surface);
}

th.is-sortable {
  cursor: pointer;
  user-select: none;
}

th.is-sortable:hover {
  color: var(--fg);
}

td {
  color: var(--fg-muted);
}

tbody tr:last-child td {
  border-bottom: none;
}

tbody tr:hover td {
  background: color-mix(in srgb, var(--surface) 60%, transparent);
}

.is-center {
  text-align: center;
}

.is-right {
  text-align: right;
}

.ui-table__th {
  display: inline-flex;
  align-items: center;
  gap: .35rem;
}

.ui-table__sort {
  display: inline-flex;
  flex-direction: column;
  gap: 2px;
}

.ui-table__sort i {
  width: 0;
  height: 0;
  border-left: 4px solid transparent;
  border-right: 4px solid transparent;
  opacity: .35;
}

.ui-table__sort i:first-child {
  border-bottom: 4px solid currentColor;
}

.ui-table__sort i:last-child {
  border-top: 4px solid currentColor;
}

.ui-table__sort.is-asc i:first-child,
.ui-table__sort.is-desc i:last-child {
  opacity: 1;
  color: var(--accent);
}

.ui-table__empty {
  padding: 2.5rem 1rem;
  text-align: center;
  color: var(--fg-faint);
}

.ui-table.is-loading tbody {
  opacity: .55;
  transition: opacity .2s var(--ease);
}

/* 窄屏: 每行折成卡片, 表头文字移到单元格前 */
@media (max-width: 720px) {
  thead {
    display: none;
  }

  table,
  tbody,
  tr,
  td {
    display: block;
    width: 100%;
  }

  tr {
    padding: .5rem .25rem;
    border-bottom: 1px solid var(--line);
  }

  tbody tr:last-child {
    border-bottom: none;
  }

  td {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    padding: .35rem .75rem;
    text-align: right;
    border-bottom: none;
  }

  td::before {
    content: attr(data-label);
    flex: 0 0 auto;
    font-size: 12px;
    color: var(--fg-faint);
    text-align: left;
  }

  td.ui-table__empty {
    justify-content: center;
  }

  td.ui-table__empty::before {
    content: none;
  }

  tbody tr:hover td {
    background: none;
  }
}
</style>
