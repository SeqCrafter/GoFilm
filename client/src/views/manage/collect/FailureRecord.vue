<template>
  <div class="page">
    <UiPageHead eyebrow="Failures" title="失效记录" desc="采集过程中失败的分页请求, 可单条或批量重试">
      <UiButton variant="primary" icon="refresh" @click="collectRecoverAll">全部重试</UiButton>
      <UiButton icon="broom" @click="cleanDoneRecord">清除已处理</UiButton>
      <UiButton variant="danger" icon="delete" @click="cleanAllRecord">清除全部</UiButton>
    </UiPageHead>

    <form class="panel admin-filters" @submit.prevent="filterRecord">
      <UiSelect v-model="params.originId" :options="options.origin" label-key="name" value-key="value"
                placeholder="采集来源"/>
      <UiSelect v-model="params.status" :options="options.status" label-key="name" value-key="value"
                placeholder="记录状态" :empty-value="-1"/>
      <UiDateRange v-model="dateGroup" class="is-wide"/>
      <div class="admin-filters__actions">
        <UiButton variant="primary" icon="search" native-type="submit">查询</UiButton>
        <UiButton @click="resetFilter">重置</UiButton>
      </div>
    </form>

    <UiTable :columns="columns" :data="records" row-key="ID" :loading="loading" max-height="calc(100vh - 360px)"
             empty-text="暂无失败记录">
      <template #cell-ID="{ row }">
        <span class="admin-mono subtle">{{ row.ID }}</span>
      </template>
      <template #cell-originName="{ row }">
        <UiTag type="accent">{{ row.originName }}</UiTag>
      </template>
      <template #cell-originId="{ row }">
        <span class="admin-mono">{{ row.originId }}</span>
      </template>
      <template #cell-collectType="{ row }">
        {{ row.collectType == 0 ? '影片详情' : '未知' }}
      </template>
      <template #cell-cause="{ row }">
        <span class="cause line-2" :title="row.cause">{{ row.cause }}</span>
      </template>
      <template #cell-status="{ row }">
        <UiTag :type="row.status == 1 ? 'warning' : 'success'">{{ row.status == 1 ? '待重试' : '已处理' }}</UiTag>
      </template>
      <template #cell-UpdatedAt="{ row }">
        <span class="admin-mono">{{ row.timeFormat }}</span>
      </template>
      <template #cell-actions="{ row }">
        <UiButton circle size="sm" variant="success" icon="refresh" title="采集重试" @click="collectRecover(row.ID)"/>
      </template>
    </UiTable>

    <div class="admin-toolbar">
      <span/>
      <UiPagination v-model:current="page.current" v-model:page-size="page.pageSize" :total="page.total"
                    :page-sizes="[10, 20, 50, 100, 500]" jumper @change="getRecords"/>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ApiGet } from '@/utils/request'
import { fmt } from '@/utils/format'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { UiButton, UiDateRange, UiPageHead, UiPagination, UiSelect, UiTable, UiTag } from '@/components/ui'
import type { UiColumn } from '@/components/ui'

const columns: UiColumn[] = [
  { key: 'ID', label: '序号' },
  { key: 'originName', label: '采集站', align: 'center' },
  { key: 'originId', label: '采集源 ID', align: 'center' },
  { key: 'collectType', label: '采集类型', align: 'center' },
  { key: 'pageNumber', label: '分页页码', align: 'center' },
  { key: 'hour', label: '采集时长', align: 'center' },
  { key: 'cause', label: '失败原因', minWidth: '200px' },
  { key: 'status', label: '状态', align: 'center' },
  { key: 'UpdatedAt', label: '执行时间', align: 'center' },
  { key: 'actions', label: '操作', align: 'center' },
]

const loading = ref(false)
const records = ref<any[]>([])
const page = reactive({ current: 1, pageCount: 0, pageSize: 10, total: 0 })
const params = reactive({ originId: '', status: -1, beginTime: '', endTime: '' })
const dateGroup = ref<string[]>([])
const options = reactive<{ origin: any[], status: any[] }>({ origin: [], status: [] })

const getRecords = () => {
  loading.value = true
  ApiGet('/manage/collect/record/list', { ...params, current: page.current, pageSize: page.pageSize }).then((resp: any) => {
    if (resp.code === 0) {
      records.value = (resp.data.list || []).map((item: any) => ({
        ...item,
        timeFormat: fmt.dateFormat(new Date(item.UpdatedAt).getTime()),
      }))
      Object.assign(page, resp.data.params.paging)
      options.origin = resp.data.options?.origin || []
      options.status = resp.data.options?.status || []
    } else {
      toast.error(resp.msg)
    }
  }).finally(() => (loading.value = false))
}

const filterRecord = () => {
  const [begin = '', end = ''] = dateGroup.value
  params.beginTime = begin
  params.endTime = end
  page.current = 1
  getRecords()
}

const resetFilter = () => {
  Object.assign(params, { originId: '', status: -1, beginTime: '', endTime: '' })
  dateGroup.value = []
  page.current = 1
  getRecords()
}

const collectRecover = (id: number) => {
  ApiGet('/manage/collect/record/retry', { id }).then((resp: any) => {
    if (toast.result(resp)) getRecords()
  })
}

// 批量操作统一走确认弹窗
const runConfirmed = async (title: string, message: string, url: string, danger = false) => {
  if (!(await confirm({ title, message, confirmText: '执行', danger }))) return
  ApiGet(url).then((resp: any) => {
    if (toast.result(resp)) getRecords()
  })
}

const collectRecoverAll = () =>
    runConfirmed('采集失败记录处理', '是否对所有失效记录进行重新采集?', '/manage/collect/record/retry/all')
const cleanDoneRecord = () =>
    runConfirmed('记录清除', '是否清除所有已处理的记录? 未处理记录会保留。', '/manage/collect/record/clear/done')
const cleanAllRecord = () =>
    runConfirmed('记录清除', '是否清除全部失败记录? 此操作不可恢复。', '/manage/collect/record/clear/all', true)

onMounted(getRecords)
</script>

<style scoped>
.cause {
  color: var(--danger);
  font-size: 12.5px;
}
</style>
