<template>
  <div class="page">
    <UiPageHead title="用户管理"/>
    <form class="panel admin-filters admin-filters--users" @submit.prevent="search">
      <UiInput v-model="filters.keyword" icon="search" placeholder="搜索用户名、昵称或邮箱" aria-label="用户搜索" clearable/>
      <UiSelect v-model="filters.role" :options="roleOptions" placeholder="全部角色" aria-label="用户角色" clearable/>
      <UiSelect v-model="filters.status" :options="statusOptions" placeholder="全部状态" aria-label="用户状态" clearable/>
      <div class="admin-filters__actions">
        <UiButton variant="primary" icon="search" native-type="submit">查询</UiButton>
        <UiButton @click="reset">重置</UiButton>
      </div>
    </form>
    <div v-if="failed" class="admin-error" role="alert"><span>用户列表加载失败，请重试。</span><UiButton size="sm" @click="load">重新加载</UiButton></div>
    <div class="admin-list-head"><span class="admin-list-head__title">用户列表<span class="admin-list-head__count">共 {{ page.total }} 人</span></span></div>
    <UiTable :columns="columns" :data="list" row-key="id" :loading="loading" empty-text="没有符合条件的用户">
      <template #cell-userName="{ row }">
        <strong>{{ row.userName }}</strong><span v-if="row.id === authState.user?.id" class="subtle">（当前账号）</span>
      </template>
      <template #cell-role="{ row }"><UiTag>{{ row.role === 'admin' ? '管理员' : '普通用户' }}</UiTag></template>
      <template #cell-status="{ row }"><UiTag :type="row.status === 0 ? 'success' : 'danger'">{{ row.status === 0 ? '正常' : '已禁用' }}</UiTag></template>
      <template #cell-createdAt="{ row }">{{ dateText(row.createdAt) }}</template>
      <template #cell-actions="{ row }">
        <span class="admin-actions">
          <UiButton size="sm" @click="openEdit(row)">编辑</UiButton>
          <UiButton size="sm" :variant="row.status === 0 ? 'danger' : 'success'" :loading="busy === row.id"
                    :disabled="busy !== null || (row.id === authState.user?.id && row.status === 0)"
                    :title="row.id === authState.user?.id ? '不能禁用当前登录账号' : ''" @click="changeStatus(row)">
            {{ row.status === 0 ? '禁用' : '启用' }}
          </UiButton>
          <UiButton size="sm" variant="danger" :disabled="busy !== null || row.id === authState.user?.id"
                    :title="row.id === authState.user?.id ? '不能删除当前登录账号' : '删除用户'" @click="removeUser(row)">删除</UiButton>
        </span>
      </template>
    </UiTable>
    <div class="admin-toolbar">
      <span class="subtle">不能禁用或删除自身及最后一个可用管理员</span>
      <UiPagination v-model:current="page.current" v-model:page-size="page.pageSize" :total="page.total"
                    :page-sizes="[10, 20, 50]" jumper @change="load"/>
    </div>
    <p class="admin-note">禁用用户将立即撤销登录凭证；重新启用后，用户需再次登录。</p>

    <UiDialog v-model="edit.open" title="编辑用户" width="480px">
      <UiField label="用户名"><UiInput :model-value="edit.userName" disabled/></UiField>
      <UiField label="昵称" hint="最多 20 个字符，留空时使用用户名">
        <UiInput v-model="edit.nickName" placeholder="显示名称"/>
      </UiField>
      <UiField label="邮箱" hint="可用于登录，不能与其它账号的用户名或邮箱重复">
        <UiInput v-model="edit.email" placeholder="选填" clearable/>
      </UiField>
      <UiField label="角色" :hint="editingSelf ? '不能修改当前登录账号的角色' : '管理员可进入后台并访问全部管理接口'">
        <UiRadioGroup v-model="edit.role" :options="editRoleOptions"/>
      </UiField>
      <template #footer>
        <UiButton @click="edit.open = false">取消</UiButton>
        <UiButton variant="primary" :loading="edit.loading" @click="saveEdit">保存</UiButton>
      </template>
    </UiDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { listManagedUsers, changeManagedUserStatus, deleteManagedUser, updateManagedUser } from '@/api/communityManage'
import type { ManagedUser } from '@/api/communityManage'
import { authState } from '@/utils/token'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { UiButton, UiDialog, UiField, UiInput, UiPageHead, UiPagination, UiRadioGroup, UiSelect, UiTable, UiTag } from '@/components/ui'
import type { UiColumn, UiOption } from '@/components/ui'

const columns: UiColumn[] = [
  { key: 'id', label: 'ID', width: '64px' },
  { key: 'userName', label: '用户名', minWidth: '150px' },
  { key: 'nickName', label: '昵称', minWidth: '120px' },
  { key: 'email', label: '邮箱', minWidth: '180px' },
  { key: 'role', label: '角色' },
  { key: 'status', label: '状态' },
  { key: 'createdAt', label: '注册时间', minWidth: '170px' },
  { key: 'actions', label: '操作', align: 'center' },
]
const roleOptions = [{ label: '管理员', value: 'admin' }, { label: '普通用户', value: 'member' }]
const statusOptions = [{ label: '正常', value: 0 }, { label: '已禁用', value: 1 }]
const filters = reactive({ keyword: '', role: '', status: '' as number | string })
let applied = { ...filters }
const page = reactive({ current: 1, pageSize: 10, total: 0, pageCount: 0 })
const list = ref<ManagedUser[]>([])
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
    const resp = await listManagedUsers({
      current: page.current, pageSize: page.pageSize, keyword: applied.keyword.trim(), role: applied.role,
      status: applied.status === '' ? undefined : Number(applied.status),
    })
    if (seq !== sequence) return
    if (resp.code !== 0) {
      toast.error(resp.msg || '用户列表加载失败')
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
const search = () => { applied = { ...filters }; page.current = 1; void load() }
const reset = () => { Object.assign(filters, { keyword: '', role: '', status: '' }); search() }
const removeUser = async (user: ManagedUser) => {
  if (busy.value !== null || user.id === authState.user?.id) return
  if (!(await confirm({ title: '删除用户', message: `确认永久删除用户「${user.userName}」？其评论、收藏、观看历史和登录凭证也会删除。`, danger: true, confirmText: '删除' }))) return
  busy.value = user.id
  try {
    const resp = await deleteManagedUser(user.id)
    if (toast.result(resp, '用户已删除')) await load()
  } catch {
    // 请求层已统一显示网络和鉴权错误。
  } finally {
    busy.value = null
  }
}

const changeStatus = async (user: ManagedUser) => {
  if (busy.value !== null) return
  const disabling = user.status === 0
  if (disabling && user.id === authState.user?.id) return
  const action = disabling ? '禁用' : '启用'
  if (!(await confirm({ title: `${action}用户`, message: `确认${action}「${user.userName}」？${disabling ? '该用户将立即退出登录。' : '该用户需要重新登录。'}`, danger: disabling, confirmText: action }))) return
  if (busy.value !== null) return
  busy.value = user.id
  try {
    const resp = await changeManagedUserStatus(user.id, disabling ? 1 : 0)
    if (toast.result(resp, `已${action}用户`)) await load()
  } catch {
    // 请求层已统一显示网络和鉴权错误。
  } finally {
    busy.value = null
  }
}
onMounted(load)
onBeforeUnmount(() => { sequence++ })

// 编辑昵称、邮箱与角色: 角色不能修改当前登录账号, 也不能降级最后一个可用管理员(服务端校验)
const edit = reactive({ open: false, loading: false, id: 0, userName: '', nickName: '', email: '', role: 'member' })
const editingSelf = computed(() => edit.id === authState.user?.id)
const editRoleOptions = computed<UiOption[]>(() => [
  { label: '管理员', value: 'admin', disabled: editingSelf.value, hint: editingSelf.value ? '不能修改当前登录账号的角色' : '' },
  { label: '普通用户', value: 'member', disabled: editingSelf.value, hint: editingSelf.value ? '不能修改当前登录账号的角色' : '' },
])
const openEdit = (user: ManagedUser) => {
  if (busy.value !== null) return
  Object.assign(edit, {
    open: true, loading: false, id: user.id, userName: user.userName,
    nickName: user.nickName || '', email: user.email || '', role: user.role,
  })
}
const saveEdit = async () => {
  if (edit.loading) return
  edit.loading = true
  try {
    const resp = await updateManagedUser({
      id: edit.id, nickName: edit.nickName.trim(), email: edit.email.trim(), role: edit.role,
    })
    if (toast.result(resp, '用户信息已更新')) {
      edit.open = false
      await load()
    }
  } catch {
    // 请求层已统一显示网络和鉴权错误。
  } finally {
    edit.loading = false
  }
}
</script>
