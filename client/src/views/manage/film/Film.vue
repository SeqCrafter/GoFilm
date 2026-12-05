<template>
  <div class="page">
    <UiPageHead title="影视信息">
      <RouterLink to="/admin/film/add" class="ui-btn ui-btn--primary">添加影片</RouterLink>
    </UiPageHead>

    <form class="panel admin-filters admin-filters--film" @submit.prevent="searchFilm">
      <UiInput v-model="params.name" icon="search" placeholder="搜索影片名称" aria-label="影片名称" clearable/>
      <UiSelect v-model="classId" :options="options.class" label-key="name" value-key="id" placeholder="全部分类"
                aria-label="影片分类" filterable :empty-value="0" @change="changeClass"/>
      <UiSelect v-model="params.year" :options="options.year" label-key="Name" value-key="Value" placeholder="全部年份" aria-label="上映年份"/>
      <UiSelect v-model="params.remarks" :options="options.remarks" label-key="Name" value-key="Value" placeholder="全部更新状态" aria-label="更新状态"/>
      <div class="admin-filters__actions">
        <UiButton variant="primary" icon="search" native-type="submit">查询</UiButton>
        <UiButton @click="resetFilter">重置</UiButton>
      </div>
      <div v-show="advancedOpen" id="film-advanced-filters" class="admin-filters__more">
        <UiSelect v-model="params.plot" :options="options.Plot" label-key="Name" value-key="Value" placeholder="全部剧情" aria-label="剧情" filterable/>
        <UiSelect v-model="params.area" :options="options.Area" label-key="Name" value-key="Value" placeholder="全部地区" aria-label="地区"/>
        <UiSelect v-model="params.language" :options="options.Language" label-key="Name" value-key="Value" placeholder="全部语言" aria-label="语言"/>
        <UiDateRange v-model="dateGroup"/>
      </div>
    </form>

    <div class="admin-list-head">
      <span class="admin-list-head__title">影片列表<span class="admin-list-head__count">共 {{ page.total }} 部</span></span>
      <button class="admin-filter-toggle" type="button" :aria-expanded="advancedOpen" aria-controls="film-advanced-filters" @click="advancedOpen = !advancedOpen">
        {{ advancedOpen ? '收起筛选' : '更多筛选' }}<span v-if="advancedCount">（{{ advancedCount }}）</span>
      </button>
    </div>
    <div class="film-batch">
      <UiButton size="sm" :disabled="loading || batchLoading || !list.length" @click="togglePageSelection">{{ pageSelectionLabel }}</UiButton>
      <template v-if="selectedMids.length">
        <span class="subtle">已选 {{ selectedMids.length }} 部</span>
        <UiButton size="sm" variant="danger" :loading="batchLoading" :disabled="loading" @click="runBatch('delete')">批量删除</UiButton>
        <UiButton size="sm" :loading="batchLoading" :disabled="loading" @click="runBatch('reset_hits')">批量热度归 0</UiButton>
        <UiButton size="sm" variant="primary" :loading="batchLoading" :disabled="loading" @click="runBatch('add_hits')">批量热度 +1</UiButton>
        <UiButton size="sm" :disabled="batchLoading" @click="selectedMids = []">取消选择</UiButton>
      </template>
    </div>
    <UiTable :columns="columns" :data="list" row-key="ID" :loading="loading" :max-height="advancedOpen ? 'calc(100vh - 390px)' : 'calc(100vh - 300px)'"
             empty-text="没有符合条件的影片">
      <template #cell-select="{ row }">
        <input type="checkbox" :checked="selectedMids.includes(String(row.mid))"
               :disabled="loading || batchLoading" :aria-label="`选择影片 ${row.name}`" @change="toggleRowSelection(row.mid)"/>
      </template>
      <template #cell-index="{ index }">
        <span class="admin-mono subtle">{{ serialNum(index) }}</span>
      </template>
      <template #cell-mid="{ row }">
        <span class="admin-mono">{{ row.mid }}</span>
      </template>
      <template #cell-name="{ row }">
        <span class="film-name line-1" :title="row.name">{{ row.name }}</span>
      </template>
      <template #cell-cName="{ row }">
        <UiTag>{{ row.cName || '暂无' }}</UiTag>
      </template>
      <template #cell-year="{ row }">
        {{ row.year > 0 ? row.year : '未知' }}
      </template>
      <template #cell-score="{ row }">
        <span :class="{ subtle: !row.score }">{{ row.score > 0 ? row.score : '暂无' }}</span>
      </template>
      <template #cell-hits="{ row }">
        <span class="admin-mono">{{ row.hits }}</span>
      </template>
      <template #cell-remarks="{ row }">
        <UiTag :type="String(row.remarks).includes('更新') ? 'warning' : 'success'">{{ row.remarks || '—' }}</UiTag>
      </template>
      <template #cell-updateStamp="{ row }">
        <span class="admin-mono">{{ fmt.dateFormat(row.updateStamp * 1000) }}</span>
      </template>
      <template #cell-actions="{ row }">
        <span class="admin-actions">
          <UiButton circle size="sm" icon="edit" title="编辑影片" @click="editFilm(row.mid)"><span class="admin-action-label">编辑</span></UiButton>
          <UiButton circle size="sm" icon="external" title="前台查看" @click="viewFilm(row.mid)"><span class="admin-action-label">查看</span></UiButton>
          <UiButton circle size="sm" variant="success" icon="refresh" title="重新采集" @click="updateFilm(row.mid)"><span class="admin-action-label">重采</span></UiButton>
          <UiButton circle size="sm" variant="danger" icon="delete" title="删除" @click="delFilm(row)"><span class="admin-action-label">删除</span></UiButton>
        </span>
      </template>
    </UiTable>

    <div class="admin-toolbar">
      <span/>
      <UiPagination v-model:current="page.current" v-model:page-size="page.pageSize" :total="page.total"
                    :page-sizes="[10, 20, 50, 100, 500]" jumper @change="getFilmPage"/>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ApiGet, ApiPost } from '@/utils/request'
import { fmt } from '@/utils/format'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { UiButton, UiDateRange, UiInput, UiPageHead, UiPagination, UiSelect, UiTable, UiTag } from '@/components/ui'
import type { UiColumn } from '@/components/ui'

const columns: UiColumn[] = [
  { key: 'select', label: '选择', width: '60px', align: 'center' },
  { key: 'index', label: '序号' },
  { key: 'mid', label: '影片 ID', align: 'center' },
  { key: 'name', label: '影片名称', minWidth: '180px' },
  { key: 'cName', label: '所属分类', align: 'center' },
  { key: 'year', label: '年份', align: 'center' },
  { key: 'score', label: '评分', align: 'center', sortable: true },
  { key: 'hits', label: '热度', align: 'center', sortable: true },
  { key: 'remarks', label: '更新状态', align: 'center' },
  { key: 'updateStamp', label: '更新时间', align: 'center', sortable: true },
  { key: 'actions', label: '操作', align: 'center' },
]

const blankParams = () => ({
  name: '', pid: 0, cid: 0, plot: '', area: '', language: '', year: '', remarks: '', beginTime: '', endTime: '',
})

const loading = ref(false)
const list = ref<any[]>([])
const page = reactive({ current: 1, pageCount: 0, pageSize: 10, total: 0 })
const params = reactive(blankParams())
const dateGroup = ref<string[]>([])
const advancedOpen = ref(false)
const advancedCount = computed(() => [params.plot, params.area, params.language, dateGroup.value.some(Boolean)].filter(Boolean).length)
const classId = ref(0)
const options = reactive<Record<string, any[]>>({ class: [], Plot: [], Area: [], Language: [], year: [], remarks: [] })
// 每个一级分类对应的 剧情/地区/语言 选项, key 为一级分类 id
let tags: Record<string, any> = {}

// 切换分类时同步 pid/cid, 一级分类变化时刷新联动的 剧情/地区/语言 选项
const changeClass = (value: any) => {
  const c = options.class.find((item) => item.id == value)
  if (!c) {
    params.pid = 0
    params.cid = 0
    return
  }
  const prevPid = params.pid
  if (c.pid <= 0) {
    params.pid = c.id
    params.cid = 0
  } else {
    params.pid = c.pid
    params.cid = c.id
  }
  if (params.pid === prevPid) return
  const t = tags[String(params.pid)]
  options.Plot = t?.Plot || []
  options.Area = t?.Area || []
  options.Language = t?.Language || []
  params.plot = ''
  params.area = ''
  params.language = ''
}

const serialNum = (index: number) => (page.current - 1) * page.pageSize + index + 1

const selectedMids = ref<string[]>([])
const batchLoading = ref(false)
const pageSelectionLabel = computed(() => list.value.length && selectedMids.value.length === list.value.length ? '取消本页全选' : '全选本页')
const toggleRowSelection = (mid: string) => {
  const id = String(mid)
  selectedMids.value = selectedMids.value.includes(id) ? selectedMids.value.filter((value) => value !== id) : [...selectedMids.value, id]
}
const togglePageSelection = () => {
  selectedMids.value = selectedMids.value.length === list.value.length ? [] : list.value.map((row) => String(row.mid))
}
const runBatch = async (action: 'delete' | 'reset_hits' | 'add_hits') => {
  if (batchLoading.value || loading.value || !selectedMids.value.length) return
  const mids = [...selectedMids.value]
  const label = { delete: '删除', reset_hits: '热度归 0', add_hits: '热度 +1' }[action]
  if (!(await confirm({ title: `批量${label}`, message: `确认对选中的 ${mids.length} 部影片执行${label}？`, danger: action !== 'add_hits', confirmText: '执行' }))) return
  if (batchLoading.value) return
  batchLoading.value = true
  try {
    const resp: any = await ApiPost('/manage/film/batch', { mids, action })
    if (toast.result(resp, '批量操作完成')) {
      if (action === 'delete' && mids.length === list.value.length && page.current > 1) page.current--
      getFilmPage()
    }
  } catch {
    // 请求层已统一显示网络和鉴权错误。
  } finally {
    batchLoading.value = false
  }
}

const getFilmPage = () => {
  selectedMids.value = []
  loading.value = true
  ApiGet('/manage/film/search/list', { ...params, current: page.current, pageSize: page.pageSize }).then((resp: any) => {
    if (resp.code === 0) {
      list.value = resp.data.list || []
      Object.assign(page, resp.data.params.paging)
      const o = resp.data.options || {}
      options.class = o.class || []
      options.remarks = o.remarks || []
      options.year = o.year || []
      tags = o.tags || {}
    } else {
      toast.error(resp.msg)
    }
  }).finally(() => (loading.value = false))
}

const searchFilm = () => {
  const [begin = '', end = ''] = dateGroup.value
  params.beginTime = begin
  params.endTime = end
  page.current = 1
  getFilmPage()
}

const resetFilter = () => {
  Object.assign(params, blankParams())
  classId.value = 0
  dateGroup.value = []
  options.Plot = []
  options.Area = []
  options.Language = []
  page.current = 1
  getFilmPage()
}

const router = useRouter()
const editFilm = (mid: string) => router.push(`/admin/film/edit/${encodeURIComponent(mid)}`)
const viewFilm = (mid: string) => window.open(`/vod/detail?id=${encodeURIComponent(mid)}`, '_blank', 'noopener')

const updateFilm = (mid: string) => {
  ApiGet('/manage/spider/update/single', { ids: mid }).then((resp: any) => toast.result(resp))
}

const delFilm = async (row: any) => {
  if (!(await confirm({ title: '删除影片', message: `确认删除影片「${row.name}」?`, danger: true, confirmText: '删除' }))) return
  ApiGet('/manage/film/search/del', { id: row.ID }).then((resp: any) => {
    if (toast.result(resp)) getFilmPage()
  })
}

onMounted(getFilmPage)
</script>

<style scoped>
.film-batch {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: .5rem;
  margin-bottom: .75rem;
}
input[type="checkbox"] {
  accent-color: var(--accent);
  width: 16px;
  height: 16px;
  cursor: pointer;
}

.film-name {
  max-width: 260px;
  font-weight: 500;
  color: var(--fg);
}
</style>
