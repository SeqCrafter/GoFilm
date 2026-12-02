<template>
  <div class="page">
    <UiPageHead eyebrow="Categories" title="影视分类" desc="一级分类控制前台导航是否展示, 二级分类可单独屏蔽">
      <UiButton icon="layers" @click="toggleAll">{{ allOpen ? '全部收起' : '全部展开' }}</UiButton>
      <UiButton variant="danger" icon="refresh" @click="resetFilmClass">重置分类信息</UiButton>
    </UiPageHead>

    <UiTable :columns="columns" :data="rows" row-key="id" :loading="loading" empty-text="暂无分类, 请先执行采集">
      <template #cell-name="{ row }">
        <span class="cls-name" :class="{ 'is-child': row.pid != 0 }">
          <button v-if="row.pid == 0 && row.children?.length" type="button" class="cls-toggle"
                  :class="{ 'is-open': expanded.has(row.id) }" :aria-label="expanded.has(row.id) ? '收起' : '展开'"
                  @click="toggle(row.id)">
            <UiIcon name="chevron-right" :size="14"/>
          </button>
          <span v-else-if="row.pid == 0" class="cls-toggle"/>
          <UiTag :type="row.pid == 0 ? 'accent' : 'default'">{{ row.name }}</UiTag>
          <span v-if="row.pid == 0 && row.children?.length" class="subtle cls-count">{{ row.children.length }} 个子类</span>
        </span>
      </template>
      <template #cell-level="{ row }">
        {{ row.pid == 0 ? '一级分类' : '二级分类' }}
      </template>
      <template #cell-show="{ row }">
        <UiSwitch v-if="row.pid == 0" v-model="row.show" active-text="展示" inactive-text="隐藏"
                  @change="changeClassState(row)"/>
        <UiSwitch v-else v-model="row.show" active-text="正常" inactive-text="屏蔽" @change="changeClassState(row)"/>
      </template>
      <template #cell-actions="{ row }">
        <span class="admin-actions">
          <UiButton circle size="sm" icon="edit" title="编辑" @click="openEdit(row.id)"/>
          <UiButton circle size="sm" variant="danger" icon="delete" title="删除" @click="delClass(row)"/>
        </span>
      </template>
    </UiTable>

    <UiDialog v-model="editOpen" title="更新分类信息" width="480px">
      <UiField label="分类名称">
        <UiInput v-model="editForm.name" placeholder="分类名称, 用于首页导航展示"/>
      </UiField>
      <UiField label="分类层级">
        <UiTag :type="editForm.pid == 0 ? 'accent' : 'default'">{{ editForm.pid == 0 ? '一级分类' : '二级分类' }}</UiTag>
      </UiField>
      <UiField label="是否展示">
        <UiSwitch v-model="editForm.show" active-text="展示" inactive-text="隐藏"/>
      </UiField>
      <UiField v-if="editForm.children?.length" label="拓展分类">
        <div class="cls-subs">
          <UiTag v-for="c in editForm.children" :key="c.id">{{ c.name }}</UiTag>
        </div>
      </UiField>
      <template #footer>
        <UiButton @click="editOpen = false">取消</UiButton>
        <UiButton variant="primary" @click="updateClass">保存</UiButton>
      </template>
    </UiDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ApiGet, ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { UiButton, UiDialog, UiField, UiIcon, UiInput, UiPageHead, UiSwitch, UiTable, UiTag } from '@/components/ui'
import type { UiColumn } from '@/components/ui'

const columns: UiColumn[] = [
  { key: 'name', label: '分类名称', minWidth: '220px' },
  { key: 'level', label: '层级', align: 'center' },
  { key: 'show', label: '是否展示', align: 'center' },
  { key: 'actions', label: '操作', align: 'center' },
]

const loading = ref(false)
const classTree = ref<any[]>([])
const expanded = reactive(new Set<number>())

// 树形数据摊平成行: 一级分类后紧跟已展开的二级分类
const rows = computed(() => {
  const out: any[] = []
  classTree.value.forEach((p) => {
    out.push(p)
    if (expanded.has(p.id)) out.push(...(p.children || []))
  })
  return out
})
const allOpen = computed(() => classTree.value.length > 0 && classTree.value.every((p) => !p.children?.length || expanded.has(p.id)))

const toggle = (id: number) => (expanded.has(id) ? expanded.delete(id) : expanded.add(id))
const toggleAll = () => {
  if (allOpen.value) expanded.clear()
  else classTree.value.forEach((p) => expanded.add(p.id))
}

const getFilmClassTree = () => {
  loading.value = true
  ApiGet('/manage/film/class/tree').then((resp: any) => {
    if (resp.code === 0) classTree.value = resp.data?.children || []
    else toast.error(resp.msg)
  }).finally(() => (loading.value = false))
}

const blankEdit = () => ({ id: -99, pid: -99, name: '', show: true, children: [] as any[] })
const editOpen = ref(false)
const editForm = ref<any>(blankEdit())

const openEdit = (id: number) => {
  ApiGet('/manage/film/class/find', { id }).then((resp: any) => {
    if (resp.code === 0) {
      editForm.value = { ...blankEdit(), ...resp.data }
      editOpen.value = true
    } else {
      toast.error(resp.msg)
    }
  })
}

const updateClass = () => {
  const { id, name, show } = editForm.value
  if (!String(name).trim()) return toast.error('分类名称不能为空')
  ApiPost('/manage/film/class/update', { id, name, show }).then((resp: any) => {
    if (toast.result(resp)) {
      editOpen.value = false
      getFilmClassTree()
    }
  })
}

const changeClassState = (row: any) => {
  ApiPost('/manage/film/class/update', { id: row.id, show: row.show }).then((resp: any) => {
    toast.result(resp)
    getFilmClassTree()
  })
}

const delClass = async (row: any) => {
  const extra = row.children?.length ? `(其下还有 ${row.children.length} 个子类)` : ''
  if (!(await confirm({ title: '删除分类', message: `确认删除分类「${row.name}」${extra}?`, danger: true, confirmText: '删除' }))) return
  ApiGet('/manage/film/class/del', { id: row.id }).then((resp: any) => {
    if (toast.result(resp)) getFilmClassTree()
  })
}

const resetFilmClass = async () => {
  if (!(await confirm({ title: '重置分类信息', message: '将从已启用的采集主站重新拉取分类, 覆盖当前分类(含名称与展示设置), 是否继续?', danger: true, confirmText: '重置' }))) return
  // 后端异步采集分类, 稍后再刷新列表
  ApiGet('/manage/spider/class/cover').then((resp: any) => {
    if (toast.result(resp)) setTimeout(getFilmClassTree, 3000)
  })
}

onMounted(getFilmClassTree)
</script>

<style scoped>
.cls-name {
  display: inline-flex;
  align-items: center;
  gap: .4rem;
}

.cls-name.is-child {
  padding-left: 2.1rem;
}

.cls-toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border-radius: 50%;
  color: var(--fg-subtle);
  transition: transform .2s var(--ease), background-color .18s var(--ease);
}

button.cls-toggle:hover {
  background: var(--surface-2);
  color: var(--accent);
}

.cls-toggle.is-open {
  transform: rotate(90deg);
}

.cls-count {
  font-size: 12px;
}

.cls-subs {
  display: flex;
  flex-wrap: wrap;
  gap: .35rem;
  padding-top: .35rem;
}
</style>
