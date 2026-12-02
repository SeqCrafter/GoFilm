<template>
  <div class="page">
    <UiPageHead eyebrow="Banners" title="海报管理" desc="首页 Hero 轮播, 按排序分值从大到小展示, 修改后需清除首页缓存才会立即生效">
      <UiButton variant="primary" icon="plus" @click="openAdd">添加海报</UiButton>
      <UiButton icon="box" @click="clearCache">清除首页缓存</UiButton>
    </UiPageHead>

    <UiTable :columns="columns" :data="banners" row-key="id" :loading="loading" empty-text="暂无海报">
      <template #cell-name="{ row }">
        <div class="bn-name">
          <strong>{{ row.name }}</strong>
          <span class="admin-mono subtle">MID {{ row.mid || '未绑定' }}</span>
        </div>
      </template>
      <template #cell-cName="{ row }">
        <UiTag>{{ row.cName || '—' }}</UiTag>
      </template>
      <template #cell-poster="{ row }">
        <img v-if="row.poster" class="admin-thumb bn-poster" :src="row.poster" alt="" loading="lazy"
             @click="Preview([row.poster])"/>
        <span v-else class="subtle">—</span>
      </template>
      <template #cell-picture="{ row }">
        <img v-if="row.picture" class="admin-thumb bn-cover" :src="row.picture" alt="" loading="lazy"
             @click="Preview([row.picture])"/>
        <span v-else class="subtle">—</span>
      </template>
      <template #cell-sort="{ row }">
        <span class="admin-mono">{{ row.sort }}</span>
      </template>
      <template #cell-remark="{ row }">
        <UiTag :type="String(row.remark).includes('更新') ? 'warning' : 'success'">{{ row.remark || '—' }}</UiTag>
      </template>
      <template #cell-actions="{ row }">
        <span class="admin-actions">
          <UiButton circle size="sm" icon="edit" title="编辑" @click="openEdit(row)"/>
          <UiButton circle size="sm" variant="danger" icon="delete" title="删除" @click="delBanner(row)"/>
        </span>
      </template>
    </UiTable>

    <UiDialog v-model="dialog.open" :title="dialog.isEdit ? '修改海报信息' : '添加海报'" width="720px">
      <!-- 绑定影片: 搜索后一键带入影片信息 -->
      <div class="bind">
        <UiField label="绑定影片" hint="输入片名搜索, 选中后点「带入影片信息」覆盖下方的名称、分类、封面、年份与状态">
          <div class="admin-inline">
            <UiSelect v-model="filmId" :options="filmOptions" label-key="name" value-key="id" remote clearable
                      :loading="searching" placeholder="输入片名搜索" :empty-value="''" @search="searchFilm"
                      @change="pickFilm"/>
            <UiButton :disabled="!film" icon="link" @click="applyFilm">带入影片信息</UiButton>
          </div>
        </UiField>
        <div v-if="film" class="film-card">
          <img class="film-card__cover" :src="film.picture" alt=""/>
          <div class="film-card__body">
            <h4 class="film-card__title">{{ film.name }}</h4>
            <p class="film-card__meta">
              <UiTag type="accent">{{ film.cName }}</UiTag>
              <span>{{ film.year }}</span>
              <span>{{ film.area }}</span>
              <span>{{ film.remarks }}</span>
            </p>
            <p class="line-1"><em>导演</em>{{ film.director || '—' }}</p>
            <p class="line-1"><em>主演</em>{{ film.actor || '—' }}</p>
            <p class="line-2"><em>剧情</em>{{ String(film.blurb || '').replaceAll('　　', '') }}</p>
          </div>
        </div>
      </div>

      <div class="admin-form">
        <UiField label="影片 ID">
          <UiInput v-model="banner.mid" number placeholder="影片唯一 ID"/>
        </UiField>
        <UiField label="影片名称">
          <UiInput v-model="banner.name" placeholder="影片名称"/>
        </UiField>
        <UiField label="影片分类">
          <UiInput v-model="banner.cName" placeholder="影片所属分类"/>
        </UiField>
        <UiField label="更新状态">
          <UiInput v-model="banner.remark" placeholder="例: 已完结"/>
        </UiField>
        <UiField label="横幅海报" class="is-full" hint="Hero 背景大图, 建议横版">
          <div class="admin-inline">
            <UiInput v-model="banner.poster" placeholder="海报访问 URL" clearable/>
            <UiUpload :loading="uploading === 'poster'" @file="(f) => onUpload(f, 'poster')"/>
          </div>
        </UiField>
        <UiField label="竖版封面" class="is-full">
          <div class="admin-inline">
            <UiInput v-model="banner.picture" placeholder="封面访问 URL" clearable/>
            <UiUpload :loading="uploading === 'picture'" @file="(f) => onUpload(f, 'picture')"/>
          </div>
        </UiField>
        <UiField label="上映年份">
          <UiNumber v-model="banner.year" :min="0" :max="2100"/>
        </UiField>
        <UiField label="排序分值" hint="-100 ~ 100, 越大越靠前">
          <UiNumber v-model="banner.sort" :min="-100" :max="100"/>
        </UiField>
      </div>

      <template #footer>
        <UiButton @click="dialog.open = false">取消</UiButton>
        <UiButton variant="primary" :loading="dialog.saving" @click="save">{{ dialog.isEdit ? '保存' : '确认添加' }}</UiButton>
      </template>
    </UiDialog>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, onMounted } from 'vue'
import { ApiGet, ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { uploadImage } from '@/utils/upload'
import { Preview } from '@/utils/preview'
import {
  UiButton, UiDialog, UiField, UiInput, UiNumber, UiPageHead, UiSelect, UiTable, UiTag, UiUpload,
} from '@/components/ui'
import type { UiColumn } from '@/components/ui'

const columns: UiColumn[] = [
  { key: 'name', label: '影片', minWidth: '160px' },
  { key: 'cName', label: '分类', align: 'center' },
  { key: 'year', label: '年份', align: 'center' },
  { key: 'poster', label: '横幅海报', align: 'center' },
  { key: 'picture', label: '封面', align: 'center' },
  { key: 'sort', label: '排序', align: 'center', sortable: true },
  { key: 'remark', label: '连载状态', align: 'center' },
  { key: 'actions', label: '操作', align: 'center' },
]

const blankBanner = () => ({ id: '', mid: 0 as number | string, name: '', cName: '', poster: '', picture: '', year: 0, remark: '', sort: 0 })

const loading = ref(false)
const banners = ref<any[]>([])
const banner = ref(blankBanner())
const dialog = reactive({ open: false, isEdit: false, saving: false })
const uploading = ref<'' | 'poster' | 'picture'>('')

const getBanners = () => {
  loading.value = true
  ApiGet('/manage/banner/list').then((resp: any) => {
    if (resp.code === 0) banners.value = resp.data || []
    else toast.error(resp.msg)
  }).finally(() => (loading.value = false))
}

const resetBind = () => {
  filmId.value = ''
  film.value = null
  filmOptions.value = []
}

const openAdd = () => {
  banner.value = blankBanner()
  resetBind()
  dialog.isEdit = false
  dialog.open = true
}

const openEdit = (row: any) => {
  // 复制一份再编辑, 取消时不影响列表
  banner.value = { ...blankBanner(), ...row }
  resetBind()
  dialog.isEdit = true
  dialog.open = true
}

const save = () => {
  const b = banner.value
  if (!b.name.trim()) return toast.error('影片名称不能为空')
  const mid = String(b.mid || '0').trim()
  if (!/^\d+$/.test(mid) || BigInt(mid) > 9223372036854775807n) return toast.error('影片 ID 格式无效')
  const payload = { ...b, mid }
  const url = dialog.isEdit ? '/manage/banner/update' : '/manage/banner/add'
  dialog.saving = true
  ApiPost(url, payload).then((resp: any) => {
    if (toast.result(resp)) {
      dialog.open = false
      getBanners()
    }
  }).finally(() => (dialog.saving = false))
}

const delBanner = async (row: any) => {
  if (!(await confirm({ title: '删除海报', message: `确认删除「${row.name}」的海报?`, danger: true, confirmText: '删除' }))) return
  ApiGet('/manage/banner/del', { id: row.id }).then((resp: any) => {
    if (toast.result(resp)) getBanners()
  })
}

const clearCache = () => {
  ApiGet('/cache/del').then((resp: any) => toast.result(resp))
}

const onUpload = async (file: File, field: 'poster' | 'picture') => {
  uploading.value = field
  const url = await uploadImage(file)
  uploading.value = ''
  if (url) banner.value[field] = url
}

// ---------------------------- 影片绑定 ----------------------------
const filmId = ref<any>('')
const film = ref<any>(null)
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
    // 只采用最后一次搜索的结果
    if (seq !== searchSeq) return
    filmOptions.value = resp.code === 0 ? resp.data?.list || [] : []
  }).finally(() => {
    if (seq === searchSeq) searching.value = false
  })
}

const pickFilm = (id: any) => {
  film.value = filmOptions.value.find((f) => f.id === id) || null
}

const applyFilm = () => {
  const f = film.value
  if (!f) return
  Object.assign(banner.value, {
    mid: f.id,
    name: f.name,
    cName: f.cName,
    picture: f.picture,
    year: parseInt(f.year) || 0,
    remark: f.remarks,
  })
  toast.success('已带入影片信息, 保存后生效')
}

onMounted(getBanners)
</script>

<style scoped>
.bn-name {
  display: flex;
  flex-direction: column;
  gap: .15rem;
}

.bn-name strong {
  font-weight: 600;
  color: var(--fg);
}

.bn-poster {
  width: 132px;
  height: 60px;
  margin: 0 auto;
}

.bn-cover {
  width: 45px;
  height: 60px;
  margin: 0 auto;
}

.bind {
  margin-bottom: 1.25rem;
  padding-bottom: 1.25rem;
  border-bottom: 1px dashed var(--line-strong);
}

.film-card {
  display: flex;
  gap: 1rem;
  margin-top: .9rem;
  padding: .85rem;
  border-radius: var(--r-md);
  background: var(--surface);
}

.film-card__cover {
  flex: 0 0 auto;
  width: 96px;
  height: 128px;
  object-fit: cover;
  border-radius: var(--r-sm);
  background: var(--surface-2);
}

.film-card__body {
  display: flex;
  flex-direction: column;
  gap: .3rem;
  min-width: 0;
  font-size: 13px;
  color: var(--fg-muted);
}

.film-card__title {
  font-family: var(--font-display);
  font-size: 16px;
  font-weight: 600;
  color: var(--fg);
}

.film-card__meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: .6rem;
  color: var(--fg-subtle);
}

.film-card__body em {
  margin-right: .5rem;
  font-style: normal;
  font-weight: 600;
  color: var(--fg-subtle);
}
</style>
