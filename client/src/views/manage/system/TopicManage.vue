<template>
  <div class="page">
    <UiPageHead eyebrow="Collections" title="专题合集" desc="按系列聚合影片, 排序值越小越靠前">
      <UiButton variant="primary" icon="plus" @click="openEdit()">新增专题</UiButton>
    </UiPageHead>

    <UiTable :columns="columns" :data="list" row-key="id" :loading="loading" empty-text="暂无专题数据">
      <template #cell-cover="{ row }">
        <img v-if="row.cover" class="admin-thumb tp-cover" :src="row.cover" alt="" loading="lazy"
             @click="Preview([row.cover])"/>
        <span v-else class="subtle">—</span>
      </template>
      <template #cell-name="{ row }">
        <strong class="tp-name">{{ row.name }}</strong>
      </template>
      <template #cell-remark="{ row }">
        <span class="line-2 tp-remark" :title="row.remark">{{ row.remark || '—' }}</span>
      </template>
      <template #cell-actions="{ row }">
        <span class="admin-actions">
          <UiButton circle size="sm" icon="external" title="前台查看" @click="viewTopic(row.id)"/>
          <UiButton circle size="sm" icon="edit" title="编辑" @click="openEdit(row)"/>
          <UiButton circle size="sm" variant="danger" icon="delete" title="删除" @click="remove(row)"/>
        </span>
      </template>
    </UiTable>

    <UiDialog v-model="dialog" :title="form.id ? '编辑专题' : '新增专题'" width="600px">
      <UiField label="专题名称">
        <UiInput v-model="form.name" placeholder="例如: 敢死队系列"/>
      </UiField>
      <UiField label="封面图">
        <div class="admin-inline">
          <UiInput v-model="form.cover" placeholder="封面图片链接" clearable/>
          <UiUpload :loading="uploading" @file="onUpload"/>
        </div>
      </UiField>
      <UiField label="排序值">
        <UiNumber v-model="form.sort" :min="0" :max="9999"/>
      </UiField>
      <UiField label="添加影片" hint="搜索片名并选中, 影片 ID 会追加到下方列表">
        <UiSelect v-model="pickId" :options="filmOptions" label-key="name" value-key="id" remote :loading="searching"
                  placeholder="输入片名搜索" @search="searchFilm" @change="appendFilm"/>
      </UiField>
      <UiField label="影片 ID" :hint="`共 ${midCount} 部, 多个 ID 用逗号分隔, 顺序即前台展示顺序`">
        <UiInput v-model="form.mids" type="textarea" :rows="3" placeholder="例: 12345,23456"/>
      </UiField>
      <UiField label="描述">
        <UiInput v-model="form.remark" type="textarea" :rows="2" placeholder="专题描述"/>
      </UiField>
      <template #footer>
        <UiButton @click="dialog = false">取消</UiButton>
        <UiButton variant="primary" :loading="saving" @click="save">保存</UiButton>
      </template>
    </UiDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ApiGet, ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { uploadImage } from '@/utils/upload'
import { Preview } from '@/utils/preview'
import { UiButton, UiDialog, UiField, UiInput, UiNumber, UiPageHead, UiSelect, UiTable, UiUpload } from '@/components/ui'
import type { UiColumn } from '@/components/ui'

const columns: UiColumn[] = [
  { key: 'id', label: 'ID', width: '64px' },
  { key: 'cover', label: '封面', align: 'center' },
  { key: 'name', label: '专题名称', minWidth: '140px' },
  { key: 'sort', label: '排序', align: 'center', sortable: true },
  { key: 'total', label: '影片数', align: 'center', sortable: true },
  { key: 'remark', label: '描述', minWidth: '200px' },
  { key: 'actions', label: '操作', align: 'center' },
]

const list = ref<any[]>([])
const loading = ref(false)
const saving = ref(false)
const uploading = ref(false)
const dialog = ref(false)
const form = reactive({ id: 0, name: '', cover: '', sort: 0, mids: '', remark: '' })

const parseMids = (s: string) => s.split(/[,，\s]+/).map((x) => x.trim()).filter(Boolean)
const midCount = computed(() => parseMids(form.mids).length)

const load = () => {
  loading.value = true
  ApiGet('/manage/topic/list').then((resp: any) => {
    list.value = resp?.code === 0 && Array.isArray(resp.data) ? resp.data : []
  }).finally(() => (loading.value = false))
}

const openEdit = (row?: any) => {
  Object.assign(form, {
    id: row?.id ?? 0,
    name: row?.name ?? '',
    cover: row?.cover ?? '',
    sort: row?.sort ?? 0,
    mids: Array.isArray(row?.mids) ? row.mids.join(',') : '',
    remark: row?.remark ?? '',
  })
  pickId.value = ''
  filmOptions.value = []
  dialog.value = true
}

const save = () => {
  if (!form.name.trim()) return toast.error('专题名称不能为空')
  const url = form.id ? '/manage/topic/update' : '/manage/topic/add'
  saving.value = true
  // 统一成英文逗号分隔并去重
  const mids = [...new Set(parseMids(form.mids))].join(',')
  ApiPost(url, { ...form, mids }).then((resp: any) => {
    if (toast.result(resp, '保存成功')) {
      dialog.value = false
      load()
    }
  }).finally(() => (saving.value = false))
}

const remove = async (row: any) => {
  if (!(await confirm({ title: '删除专题', message: `确认删除专题「${row.name}」?`, danger: true, confirmText: '删除' }))) return
  ApiGet('/manage/topic/del', { id: row.id }).then((resp: any) => {
    if (toast.result(resp, '删除成功')) load()
  })
}

const viewTopic = (id: number) => window.open(`/topic/${id}`, '_blank', 'noopener')

const onUpload = async (file: File) => {
  uploading.value = true
  const url = await uploadImage(file)
  uploading.value = false
  if (url) form.cover = url
}

// ---------------------------- 搜索添加影片 ----------------------------
const pickId = ref<any>('')
const filmOptions = ref<any[]>([])
const searching = ref(false)
let searchSeq = 0

const searchFilm = (keyword: string) => {
  if (!keyword) {
    filmOptions.value = []
    return
  }
  const seq = ++searchSeq
  searching.value = true
  ApiGet('/searchFilm', { keyword, current: 1 }).then((resp: any) => {
    if (seq !== searchSeq) return
    filmOptions.value = resp.code === 0 ? resp.data?.list || [] : []
  }).finally(() => {
    if (seq === searchSeq) searching.value = false
  })
}

const appendFilm = (id: any) => {
  if (!id) return
  const mids = parseMids(form.mids)
  const film = filmOptions.value.find((f) => f.id === id)
  if (mids.includes(String(id))) {
    toast.warning(`「${film?.name ?? id}」已在专题中`)
  } else {
    form.mids = [...mids, String(id)].join(',')
    toast.success(`已添加「${film?.name ?? id}」`)
  }
  pickId.value = ''
}

onMounted(load)
</script>

<style scoped>
.tp-cover {
  width: 72px;
  height: 44px;
  margin: 0 auto;
}

.tp-name {
  font-weight: 600;
  color: var(--fg);
}

.tp-remark {
  max-width: 320px;
  font-size: 13px;
}
</style>
