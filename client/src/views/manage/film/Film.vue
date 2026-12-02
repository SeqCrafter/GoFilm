<template>
  <div class="page">
    <UiPageHead eyebrow="Library" title="影视信息" desc="检索已入库影片, 单片重新采集或删除">
      <RouterLink to="/admin/film/add" class="ui-btn ui-btn--primary">添加影片</RouterLink>
    </UiPageHead>

    <form class="panel admin-filters" @submit.prevent="searchFilm">
      <UiInput v-model="params.name" icon="search" placeholder="片名搜索" clearable/>
      <UiSelect v-model="classId" :options="options.class" label-key="name" value-key="id" placeholder="影片分类"
                filterable :empty-value="0" @change="changeClass"/>
      <UiSelect v-model="params.plot" :options="options.Plot" label-key="Name" value-key="Value" placeholder="剧情筛选"
                filterable/>
      <UiSelect v-model="params.area" :options="options.Area" label-key="Name" value-key="Value" placeholder="地区筛选"/>
      <UiSelect v-model="params.language" :options="options.Language" label-key="Name" value-key="Value"
                placeholder="语言筛选"/>
      <UiSelect v-model="params.year" :options="options.year" label-key="Name" value-key="Value" placeholder="上映年份"/>
      <UiSelect v-model="params.remarks" :options="options.remarks" label-key="Name" value-key="Value"
                placeholder="更新状态"/>
      <UiDateRange v-model="dateGroup" class="is-wide"/>
      <div class="admin-filters__actions">
        <UiButton variant="primary" icon="search" native-type="submit">查询</UiButton>
        <UiButton @click="resetFilter">重置</UiButton>
      </div>
    </form>

    <UiTable :columns="columns" :data="list" row-key="ID" :loading="loading" max-height="calc(100vh - 420px)"
             empty-text="没有符合条件的影片">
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
          <UiButton circle size="sm" icon="external" title="前台查看" @click="viewFilm(row.mid)"/>
          <UiButton circle size="sm" variant="success" icon="refresh" title="重新采集" @click="updateFilm(row.mid)"/>
          <UiButton circle size="sm" variant="danger" icon="delete" title="删除" @click="delFilm(row)"/>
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
import { onMounted, reactive, ref } from 'vue'
import { ApiGet } from '@/utils/request'
import { fmt } from '@/utils/format'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { UiButton, UiDateRange, UiInput, UiPageHead, UiPagination, UiSelect, UiTable, UiTag } from '@/components/ui'
import type { UiColumn } from '@/components/ui'

const columns: UiColumn[] = [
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

const getFilmPage = () => {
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

const viewFilm = (mid: number) => window.open(`/vod/detail?id=${mid}`, '_blank', 'noopener')

const updateFilm = (mid: number) => {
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
.film-name {
  max-width: 260px;
  font-weight: 500;
  color: var(--fg);
}
</style>
