<template>
  <div class="page">
    <UiPageHead eyebrow="Schedule" title="定时任务" desc="按 Cron 表达式周期执行采集或失败重试">
      <UiButton variant="primary" icon="clock" @click="openAdd">创建定时任务</UiButton>
    </UiPageHead>

    <UiTable :columns="columns" :data="taskList" row-key="id" :loading="loading" empty-text="暂无定时任务">
      <template #cell-id="{ row }">
        <span class="admin-mono subtle">{{ row.id }}</span>
      </template>
      <template #cell-spec="{ row }">
        <code class="admin-mono nowrap">{{ row.spec }}</code>
      </template>
      <template #cell-model="{ row }">
        <UiTag type="accent">{{ modelText(row.model) }}</UiTag>
      </template>
      <template #cell-state="{ row }">
        <UiSwitch v-model="row.state" @change="changeTaskState(row)"/>
      </template>
      <template #cell-preV="{ row }">
        <span class="admin-mono">{{ timeText(row.preV) }}</span>
      </template>
      <template #cell-next="{ row }">
        <span class="admin-mono">{{ timeText(row.next) }}</span>
      </template>
      <template #cell-actions="{ row }">
        <span class="admin-actions">
          <UiButton circle size="sm" icon="edit" title="编辑" @click="openEdit(row.id)"/>
          <UiButton circle size="sm" variant="danger" icon="delete" title="删除" @click="delTask(row)"/>
        </span>
      </template>
    </UiTable>

    <!-- 创建任务 -->
    <UiDialog v-model="addOpen" title="创建定时任务" width="600px">
      <UiField label="任务周期" hint="Cron 表达式(含秒), 例: 0 */20 * * * ? 表示每 20 分钟执行一次">
        <UiInput v-model="addForm.spec" placeholder="0 */20 * * * ?"/>
      </UiField>
      <UiField label="任务描述">
        <UiInput v-model="addForm.remark" placeholder="定时任务描述信息"/>
      </UiField>
      <UiField label="任务类型" :hint="modelOptions.find((m) => m.value === addForm.model)?.hint">
        <UiRadioGroup v-model="addForm.model" :options="modelOptions"/>
      </UiField>
      <UiField v-if="addForm.model == 1" label="资源绑定">
        <UiSelect v-model="addForm.ids" :options="options" label-key="name" value-key="id" multiple :max-tags="3"
                  placeholder="选择要采集的站点"/>
      </UiField>
      <UiField v-if="addForm.model != 2" label="采集时长" hint="采集最近 x 小时更新的影片, 负数表示采集全部">
        <UiNumber v-model="addForm.time" :step="1" unit="小时"/>
      </UiField>
      <UiField label="任务状态">
        <UiSwitch v-model="addForm.state" active-text="开启" inactive-text="禁用"/>
      </UiField>
      <template #footer>
        <UiButton @click="addOpen = false">取消</UiButton>
        <UiButton variant="primary" @click="addTask">添加</UiButton>
      </template>
    </UiDialog>

    <!-- 修改任务: 周期和类型创建后不可修改 -->
    <UiDialog v-model="editOpen" title="修改定时任务" width="600px">
      <UiField label="任务标识">
        <span class="admin-mono field-text">{{ editForm.id }}</span>
      </UiField>
      <UiField label="任务周期">
        <code class="admin-mono field-text">{{ editForm.spec }}</code>
      </UiField>
      <UiField label="任务类型">
        <UiTag type="accent">{{ modelText(editForm.model) }}</UiTag>
      </UiField>
      <UiField label="任务描述">
        <UiInput v-model="editForm.remark" placeholder="定时任务描述信息"/>
      </UiField>
      <UiField v-if="editForm.model == 1" label="资源绑定">
        <UiSelect v-model="editForm.ids" :options="options" label-key="name" value-key="id" multiple :max-tags="3"
                  placeholder="选择要采集的站点"/>
      </UiField>
      <UiField v-if="editForm.model != 2" label="采集时长" hint="采集最近 x 小时更新的影片, 负数表示采集全部">
        <UiNumber v-model="editForm.time" :step="1" unit="小时"/>
      </UiField>
      <UiField label="任务状态">
        <UiSwitch v-model="editForm.state" active-text="开启" inactive-text="禁用"/>
      </UiField>
      <template #footer>
        <UiButton @click="editOpen = false">取消</UiButton>
        <UiButton variant="primary" @click="updateTask">保存</UiButton>
      </template>
    </UiDialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ApiGet, ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import {
  UiButton, UiDialog, UiField, UiInput, UiNumber, UiPageHead, UiRadioGroup, UiSelect, UiSwitch, UiTable, UiTag,
} from '@/components/ui'
import type { UiColumn } from '@/components/ui'

const columns: UiColumn[] = [
  { key: 'id', label: '任务 ID' },
  { key: 'remark', label: '任务描述', minWidth: '160px' },
  { key: 'spec', label: '周期' },
  { key: 'model', label: '任务类型', align: 'center' },
  { key: 'state', label: '启用', align: 'center' },
  { key: 'preV', label: '上次执行', align: 'center' },
  { key: 'next', label: '下次执行', align: 'center' },
  { key: 'actions', label: '操作', align: 'center' },
]

const modelOptions = [
  { label: '自动更新', value: 0, hint: '执行所有已启用站点的采集任务' },
  { label: '自定义更新', value: 1, hint: '只执行指定站点的采集任务' },
  { label: '采集重试', value: 2, hint: '对失败的采集记录进行重试' },
]
// 后端对未执行过的任务返回 Go 的零值时间 0001-01-01, 显示为「尚未执行」
const timeText = (t?: string) => (!t || t.startsWith('0001-') ? '尚未执行' : t)
const modelText = (m: number) => modelOptions.find((o) => o.value === m)?.label ?? '未知'

const loading = ref(false)
const taskList = ref<any[]>([])
const options = ref<any[]>([])

const blankAdd = () => ({ spec: '', remark: '', model: 1, ids: [] as string[], time: 0, state: false })
const blankEdit = () => ({ id: '', cid: '', spec: '', remark: '', model: 1, ids: [] as string[], time: 0, state: false })
const addOpen = ref(false)
const editOpen = ref(false)
const addForm = ref(blankAdd())
const editForm = ref<any>(blankEdit())

const getTaskList = () => {
  loading.value = true
  ApiGet('/manage/cron/list').then((resp: any) => {
    if (resp.code === 0) {
      taskList.value = resp.data || []
    } else {
      taskList.value = []
      toast.warning(resp.msg)
    }
  }).finally(() => (loading.value = false))
}

const getOptions = () => {
  ApiGet('/manage/collect/options').then((resp: any) => {
    if (resp.code === 0) options.value = resp.data || []
    else toast.error(resp.msg)
  })
}

const openAdd = () => {
  addForm.value = blankAdd()
  addOpen.value = true
  getOptions()
}

const addTask = () => {
  if (!addForm.value.spec.trim()) return toast.error('任务周期不能为空')
  ApiPost('/manage/cron/add', addForm.value).then((resp: any) => {
    if (toast.result(resp)) {
      addOpen.value = false
      getTaskList()
    }
  })
}

const openEdit = (id: string) => {
  getOptions()
  ApiGet('/manage/cron/find', { id }).then((resp: any) => {
    if (resp.code === 0) {
      editForm.value = { ...blankEdit(), ...resp.data, ids: resp.data?.ids || [] }
      editOpen.value = true
    } else {
      toast.error(resp.msg)
    }
  })
}

const updateTask = () => {
  const { id, ids, time, state, remark } = editForm.value
  ApiPost('/manage/cron/update', { id, ids, time, state, remark }).then((resp: any) => {
    if (toast.result(resp)) {
      editOpen.value = false
      getTaskList()
    }
  })
}

const delTask = async (row: any) => {
  if (!(await confirm({ title: '删除定时任务', message: `确认删除任务「${row.remark || row.id}」?`, danger: true, confirmText: '删除' }))) return
  ApiGet('/manage/cron/del', { id: row.id }).then((resp: any) => {
    if (toast.result(resp)) getTaskList()
  })
}

const changeTaskState = (row: any) => {
  ApiPost('/manage/cron/change', { id: row.id, state: row.state }).then((resp: any) => {
    toast.result(resp)
    getTaskList()
  })
}

onMounted(getTaskList)
</script>

<style scoped>
.nowrap {
  white-space: nowrap;
}

.field-text {
  display: inline-block;
  padding-top: .5rem;
  color: var(--fg);
}
</style>
