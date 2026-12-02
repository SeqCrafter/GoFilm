<template>
  <div class="page">
    <UiPageHead eyebrow="Comments" title="评论管理" desc="按内容、作者、影片及集数检索评论。当前评论直接公开，删除后无法恢复。">
      <UiButton icon="warning" @click="showReports">查看播放报错</UiButton>
    </UiPageHead>
    <form class="panel admin-filters" @submit.prevent="search">
      <UiInput v-model="filters.keyword" prefix="评论内容" placeholder="关键词搜索" clearable/>
      <UiInput v-model="filters.userId" prefix="用户 ID" placeholder="全部用户" clearable/>
      <UiInput v-model="filters.mid" prefix="影片 ID" placeholder="全部影片" clearable/>
      <UiInput v-model="filters.episode" prefix="集数序号" placeholder="从 1 开始，留空为全部" clearable/>
      <div class="admin-filters__actions">
        <UiButton variant="primary" icon="search" native-type="submit">查询</UiButton>
        <UiButton @click="reset">重置</UiButton>
      </div>
    </form>
    <p v-if="failed" class="subtle" role="alert">评论列表加载失败，请重新查询。</p>
    <UiTable :columns="columns" :data="list" row-key="id" :loading="loading" empty-text="没有符合条件的评论">
      <template #cell-author="{ row }">
        <span>{{ row.nickName || row.userName || '用户已删除' }}</span>
        <div class="subtle">{{ row.userName || '—' }} · ID {{ row.userId }}</div>
      </template>
      <template #cell-movie="{ row }">
        <RouterLink :to="{ path: '/vod/detail', query: { id: row.mid } }" target="_blank" rel="noopener">{{ row.movieName || '影片已下架' }}</RouterLink>
        <div class="subtle">ID {{ row.mid }} · 第 {{ row.episode + 1 }} 集</div>
      </template>
      <template #cell-content="{ row }"><p class="comment-content">{{ row.content }}</p></template>
      <template #cell-createdAt="{ row }">{{ dateText(row.createdAt) }}</template>
      <template #cell-actions="{ row }">
        <UiButton size="sm" variant="danger" icon="delete" :disabled="busy !== null" :loading="busy === row.id" @click="remove(row)">删除</UiButton>
      </template>
    </UiTable>
    <div class="admin-toolbar">
      <span class="subtle">删除操作由服务器验证管理员权限</span>
      <UiPagination v-model:current="page.current" v-model:page-size="page.pageSize" :total="page.total"
                    :page-sizes="[10, 20, 50]" jumper @change="load"/>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { listManagedComments, deleteManagedComment } from '@/api/communityManage'
import type { ManagedComment } from '@/api/communityManage'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { UiButton, UiInput, UiPageHead, UiPagination, UiTable } from '@/components/ui'
import type { UiColumn } from '@/components/ui'

const columns: UiColumn[] = [
  { key: 'id', label: 'ID', width: '64px' },
  { key: 'author', label: '作者', minWidth: '150px' },
  { key: 'movie', label: '影片 / 集数', minWidth: '180px' },
  { key: 'content', label: '评论内容', minWidth: '260px' },
  { key: 'createdAt', label: '发布时间', minWidth: '170px' },
  { key: 'actions', label: '操作', align: 'center' },
]
const filters = reactive({ keyword: '', userId: '', mid: '', episode: '' })
let applied: { keyword: string; userId?: number; mid?: string; episode?: number } = { keyword: '' }
const page = reactive({ current: 1, pageSize: 10, total: 0, pageCount: 0 })
const list = ref<ManagedComment[]>([])
const loading = ref(false)
const failed = ref(false)
const busy = ref<number | null>(null)
let sequence = 0
const dateText = (value: string) => value ? new Date(value).toLocaleString('zh-CN', { hour12: false }) : '—'

const load = async () => {
  const seq = ++sequence
  loading.value = true
  failed.value = false
  try {
    const resp = await listManagedComments({ ...applied, current: page.current, pageSize: page.pageSize })
    if (seq !== sequence) return
    if (resp.code !== 0) {
      toast.error(resp.msg || '评论列表加载失败')
      failed.value = true
      list.value = []
      page.total = 0
      return
    }
    Object.assign(page, resp.data.paging)
    if (page.current > Math.max(1, page.pageCount)) {
      page.current = Math.max(1, page.pageCount)
      return await load()
    }
    list.value = resp.data.list || []
  } catch {
    if (seq === sequence) {
      failed.value = true
      list.value = []
      page.total = 0
    }
  } finally {
    if (seq === sequence) loading.value = false
  }
}
const search = () => {
  const mid = filters.mid.trim()
  if (mid && (!/^\d+$/.test(mid) || BigInt(mid) < 1n || BigInt(mid) > 9223372036854775807n)) {
    toast.error('影片 ID 必须为有效的正整数，或留空')
    return
  }
  for (const value of [filters.userId, filters.episode]) {
    if (value.trim() !== '' && (!/^\d+$/.test(value.trim()) || !Number.isSafeInteger(Number(value)) || Number(value) < 1)) {
      toast.error('用户 ID、影片 ID 和集数序号必须为正整数，或留空')
      return
    }
  }
  applied = {
    keyword: filters.keyword.trim(),
    userId: filters.userId.trim() ? Number(filters.userId) : undefined,
    mid: mid || undefined,
    // 后端沿用零基集数索引，后台界面显示为第一集、第二集。
    episode: filters.episode.trim() ? Number(filters.episode) - 1 : undefined,
  }
  page.current = 1
  void load()
}
const reset = () => { Object.assign(filters, { keyword: '', userId: '', mid: '', episode: '' }); search() }
const showReports = () => { Object.assign(filters, { keyword: '[播放报错]', userId: '', mid: '', episode: '' }); search() }
const remove = async (comment: ManagedComment) => {
  if (busy.value !== null) return
  if (!(await confirm({ title: '删除评论', message: `确认永久删除评论 #${comment.id}？此操作无法恢复。`, danger: true, confirmText: '删除' }))) return
  if (busy.value !== null) return
  busy.value = comment.id
  try {
    const resp = await deleteManagedComment(comment.id)
    if (toast.result(resp, '评论已删除')) await load()
  } catch {
    // 请求层已统一显示网络和鉴权错误。
  } finally {
    busy.value = null
  }
}
onMounted(load)
onBeforeUnmount(() => { sequence++ })
</script>

<style scoped>
.comment-content { white-space: pre-wrap; overflow-wrap: anywhere; max-width: 520px; max-height: 180px; overflow-y: auto; }
</style>
