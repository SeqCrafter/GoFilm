<template>
  <div class="page">
    <UiPageHead eyebrow="Tools" title="批量热度"
                desc="按影片名称批量调整热度, 让首页「正在热播」与热度榜显示期望的影片"/>

    <form class="panel hits" @submit.prevent="run">
      <UiField label="影片名称" hint="一行一个, 最多 200 个, 重复的会自动去掉" stack>
        <textarea v-model="form.names" class="hits__names" rows="10" aria-label="影片名称列表"
                  placeholder="一行填写一个影片名称, 例如:&#10;庆余年&#10;繁花&#10;狂飙"/>
      </UiField>
      <div class="hits__row">
        <UiField label="热度数值">
          <UiNumber v-model="form.value" :min="0" :max="1000000000" :step="1000"/>
        </UiField>
        <UiField label="操作方式">
          <UiRadioGroup v-model="form.mode" :options="modeOptions"/>
        </UiField>
      </div>
      <UiField label="更新时间" hint="本周热播榜只收录 7 天内更新的影片, 勾选后这些影片会同时进入榜单">
        <UiSwitch v-model="form.refresh" active-text="同时刷新" inactive-text="保持不变"/>
      </UiField>
      <div class="hits__foot">
        <span class="subtle">已填写 {{ nameCount }} 个影片名称</span>
        <span class="grow"/>
        <UiButton variant="primary" native-type="submit" :loading="loading">执行</UiButton>
      </div>
    </form>

    <section v-if="result" class="panel hits__result">
      <header class="hits__result-head">
        <strong>处理结果</strong>
        <span class="subtle">已更新 {{ result.updated }} · 未匹配 {{ result.missing }} · 候选冲突 {{ result.ambiguous }}</span>
      </header>
      <ul class="hits__list">
        <li v-for="item in result.list" :key="item.name" class="hits__item">
          <span class="hits__name line-1" :title="item.name">{{ item.name }}</span>
          <span class="hits__meta subtle">{{ describe(item) }}</span>
          <UiTag :type="statusType(item.status)">{{ statusLabel(item.status) }}</UiTag>
        </li>
      </ul>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { UiButton, UiField, UiNumber, UiPageHead, UiRadioGroup, UiSwitch, UiTag } from '@/components/ui'
import type { UiOption } from '@/components/ui'

/*
  工具: 批量热度
  名称按行拆分并去重, 后端先精确匹配影片名, 没有精确命中时退回模糊匹配,
  模糊命中多个候选时不修改, 由管理员改用全名重新提交
*/
interface HitsResultItem {
  name: string
  status: 'updated' | 'similar' | 'ambiguous' | 'missing'
  count?: number
  hits?: number
  matches?: string[]
}

interface HitsResult {
  list: HitsResultItem[]
  updated: number
  missing: number
  ambiguous: number
}

const MAX_NAMES = 200
const modeOptions: UiOption[] = [
  { label: '设为指定值', value: 'set' },
  { label: '在原热度上增加', value: 'add' },
]
const form = reactive({ names: '', value: 1000, mode: 'add', refresh: true })
const loading = ref(false)
const result = ref<HitsResult | null>(null)

const nameList = computed(() => {
  const seen = new Set<string>()
  const list: string[] = []
  form.names.split('\n').forEach((raw) => {
    const name = raw.trim()
    if (!name || seen.has(name)) return
    seen.add(name)
    list.push(name)
  })
  return list
})
const nameCount = computed(() => nameList.value.length)

const statusLabel = (status: string) => ({
  updated: '已更新', similar: '模糊匹配', ambiguous: '多个候选', missing: '未匹配',
} as Record<string, string>)[status] || status
const statusType = (status: string) => (
  status === 'updated' ? 'success' : status === 'missing' ? 'danger' : 'warning'
) as 'success' | 'warning' | 'danger'

const describe = (item: HitsResultItem) => {
  if (item.status === 'updated') return `热度已更新为 ${item.hits}${item.count && item.count > 1 ? ` · 共 ${item.count} 部` : ''}`
  if (item.status === 'similar') return `按「${(item.matches || []).join('、')}」匹配 · 热度 ${item.hits}`
  if (item.status === 'ambiguous') return `候选: ${(item.matches || []).join('、')}`
  return '片库中没有找到同名影片'
}

const run = async () => {
  if (loading.value) return
  if (!nameList.value.length) return toast.error('请至少填写一个影片名称')
  if (nameList.value.length > MAX_NAMES) return toast.error(`一次最多处理 ${MAX_NAMES} 个影片名称`)
  const action = form.mode === 'add' ? `增加 ${form.value}` : `设为 ${form.value}`
  const message = `将 ${nameList.value.length} 个影片名称的热度${action}${form.refresh ? ', 并同时刷新更新时间' : ''}, 是否继续?`
  if (!(await confirm({ title: '批量热度', message, confirmText: '执行' }))) return
  loading.value = true
  try {
    const resp: any = await ApiPost('/manage/tool/hits', {
      names: nameList.value, value: form.value, mode: form.mode, refresh: form.refresh,
    })
    if (toast.result(resp, '热度处理完成')) result.value = resp.data
  } catch {
    // 请求层已统一显示网络和鉴权错误。
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.hits {
  max-width: 860px;
  padding: 1.5rem;
  --field-label-w: 96px;
}

.hits__names {
  width: 100%;
  min-height: 180px;
  padding: .6rem .75rem;
  font: inherit;
  font-size: 13.5px;
  line-height: 1.7;
  color: var(--fg);
  border-radius: var(--r-sm);
  border: 1px solid var(--line-strong);
  background: var(--bg);
  resize: vertical;
}

.hits__names::placeholder {
  color: var(--fg-faint);
}

.hits__row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 1.5rem;
  margin-top: .95rem;
}

.hits__row .ui-field + .ui-field {
  margin-top: 0;
}

.hits__foot {
  display: flex;
  align-items: center;
  gap: .5rem;
  margin-top: 1.5rem;
  padding-top: 1.25rem;
  border-top: 1px solid var(--line);
}

.grow {
  flex: 1 1 auto;
}

.hits__result {
  max-width: 860px;
  margin-top: 1rem;
  padding: 1.2rem 1.5rem;
}

.hits__result-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: .5rem;
  padding-bottom: .6rem;
  font-size: 13.5px;
  border-bottom: 1px solid var(--line);
}

.hits__list {
  display: flex;
  flex-direction: column;
}

.hits__item {
  display: flex;
  align-items: center;
  gap: .75rem;
  padding: .55rem 0;
  font-size: 13px;
  border-bottom: 1px solid var(--line);
}

.hits__item:last-child {
  border-bottom: 0;
}

.hits__name {
  flex: 0 1 200px;
  min-width: 0;
  font-weight: 500;
  color: var(--fg);
}

.hits__meta {
  flex: 1 1 auto;
  min-width: 0;
  overflow-wrap: anywhere;
}

@media (max-width: 720px) {
  .hits__row {
    grid-template-columns: minmax(0, 1fr);
    gap: .95rem;
  }
}
</style>
