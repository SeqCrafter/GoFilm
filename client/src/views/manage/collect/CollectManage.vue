<template>
  <div class="page">
    <UiPageHead title="影视采集">
      <UiButton variant="primary" icon="plus" @click="openAdd">添加采集站</UiButton>
      <UiButton icon="send" @click="openBatch">一键采集</UiButton>
    </UiPageHead>

    <p v-if="!loading && siteList.length && !hasMaster" class="master-tip" role="alert">
      <UiIcon name="warning" :size="16"/>
      <span>当前没有已启用的<b>采集主站</b>。附属站点只采集播放地址, 影片信息由主站入库, 所以只采附属站点时前台不会有影片。
        请点击某个站点的「编辑」, 把站点权重设为「主站点」并启用后再采集。</span>
    </p>

    <details class="collect-guide">
      <summary><UiIcon name="warning" :size="16"/>采集前须知<span class="collect-guide__hint">主站切换与增量范围</span></summary>
      <p>巨量默认采集 jlplayer 完整播放页，支持手动切换线路。切换主站后，上游影片 ID 与旧站不同，请先确认旧片库处理方式及分类映射，再启用采集；不要直接运行「清空并重新采集」。增量范围为 1～168 小时，建议 24 小时。</p>
    </details>

    <!-- 采集任务进度 -->
    <section v-if="tasks.length" class="tasks" aria-label="采集任务进度">
      <header class="tasks__head">
        <h2 class="tasks__title">采集任务</h2>
        <span class="subtle tasks__hint">{{ runningCount ? `${runningCount} 个任务执行中, 自动刷新` : '已结束的任务保留 30 分钟' }}</span>
      </header>
      <article v-for="t in tasks" :key="taskKey(t)" class="task" :class="`task--${t.status}`">
        <div class="task__row">
          <span class="task__name">{{ t.name }}</span>
          <UiTag :type="STATUS[t.status]?.tag ?? 'default'">{{ STATUS[t.status]?.text ?? t.status }}</UiTag>
          <span class="task__stage subtle">{{ isActive(t) ? t.stage : hourText(t.hour) }}</span>
          <span class="grow"/>
          <span class="admin-mono task__count">
            {{ t.done + t.failed }} / {{ t.total || '?' }} 页<template v-if="t.failed"> · 失败 {{ t.failed }}</template>
            <template v-if="t.skipped"> · 跳过 {{ t.skipped }} 部</template>
          </span>
          <span class="admin-mono subtle task__time">{{ elapsed(t) }}</span>
          <UiButton v-if="t.status === 'running'" size="sm" :loading="stopPending.has(taskKey(t))"
                    :disabled="!t.taskToken" :title="t.taskToken ? '停止本次采集' : '请刷新进度后再停止'"
                    @click="stopTask(t)">停止</UiButton>
          <button v-if="!isActive(t)" type="button" class="task__close" title="关闭" aria-label="关闭该任务"
                  @click="removeTask(t)">
            <UiIcon name="close" :size="14"/>
          </button>
        </div>
        <div class="task__bar" role="progressbar" :aria-valuenow="percent(t)" aria-valuemin="0" aria-valuemax="100">
          <span class="task__bar-ok" :style="{ width: `${barPart(t, t.done)}%` }"/>
          <span class="task__bar-fail" :style="{ width: `${barPart(t, t.failed)}%` }"/>
        </div>
        <p v-if="t.status === 'stopping'" class="task__msg task__msg--ok">正在停止，等待在途页完成；已采集数据保留。</p>
        <p v-else-if="t.status === 'stopped'" class="task__msg task__msg--ok">{{ t.message || '本次采集已停止，已采集数据保留；不支持恢复，可重新发起采集。' }}</p>
        <p v-else-if="t.message && t.status !== 'success'" class="task__msg">{{ t.message }}</p>
        <p v-else-if="t.status === 'success'" class="task__msg task__msg--ok">采集完成, 几秒后自动关闭</p>
      </article>
    </section>

    <div class="admin-list-head"><span class="admin-list-head__title">采集站列表<span class="admin-list-head__count">共 {{ siteList.length }} 个</span></span></div>
    <UiTable :columns="columns" :data="siteList" row-key="id" :loading="loading" empty-text="还没有采集站，点击「添加采集站」开始配置">
      <template #cell-name="{ row }">
        <span class="site-name">{{ row.name }}</span>
      </template>
      <template #cell-uri="{ row }">
        <a class="site-uri line-1" :href="row.uri" target="_blank" rel="noreferrer" :title="row.uri">{{ row.uri }}</a>
      </template>
      <template #cell-resultModel="{ row }">
        <UiTag>{{ row.resultModel == 0 ? 'JSON' : 'XML' }}</UiTag>
      </template>
      <template #cell-collectType="{ row }">
        <UiTag>{{ typeText(row.collectType) }}</UiTag>
      </template>
      <template #cell-grade="{ row }">
        <UiTag :type="row.grade == 0 ? 'accent' : 'default'">{{ row.grade == 0 ? '采集主站' : '附属站点' }}</UiTag>
      </template>
      <template #cell-interval="{ row }">
        <span class="admin-mono">{{ row.interval > 0 ? `${row.interval} ms` : '无限制' }}</span>
      </template>
      <template #cell-syncPictures="{ row }">
        <UiSwitch v-model="row.syncPictures" :disabled="row.grade == 1" @change="changeSourceState(row)"/>
      </template>
      <template #cell-state="{ row }">
        <UiSwitch v-model="row.state" @change="changeSourceState(row)"/>
      </template>
      <template #cell-cd="{ row }">
        <UiSelect v-model="row.cd" :options="collectDuration" size="sm"/>
      </template>
      <template #cell-actions="{ row }">
        <span class="admin-actions">
          <UiButton circle size="sm" variant="success" icon="play" title="开始采集" :disabled="siteBusy(row.id)" @click="startTask(row)"><span class="admin-action-label">采集</span></UiButton>
          <UiButton circle size="sm" icon="layers" title="分类映射" @click="openMapping(row)"><span class="admin-action-label">映射</span></UiButton>
          <UiButton circle size="sm" icon="edit" title="编辑" @click="openEdit(row.id)"><span class="admin-action-label">编辑</span></UiButton>
          <UiButton circle size="sm" variant="danger" icon="delete" title="删除" @click="delSourceSite(row)"><span class="admin-action-label">删除</span></UiButton>
        </span>
      </template>
    </UiTable>

    <div class="admin-toolbar">
      <p class="subtle tip">只有采集主站可以开启图片同步; 「采集方式」决定单站采集的时间范围。</p>
    </div>
    <details class="collect-danger">
      <summary>危险操作<span>清空片库与重新采集</span></summary>
      <div class="collect-danger__body">
        <p>以下操作会清空影片数据。切换主站时，请先确认旧片库处理方式与分类映射。</p>
        <div class="admin-toolbar__group">
          <UiButton variant="danger" icon="delete" @click="openDanger('clear')">清空影片</UiButton>
          <UiButton variant="danger" icon="refresh" @click="openDanger('zero')">清空并重新采集</UiButton>
        </div>
      </div>
    </details>

    <!-- 添加 / 修改采集站 -->
    <UiDialog v-model="siteDialog.open" :title="siteDialog.isEdit ? '修改资源站信息' : '添加采集站点'" width="620px">
      <UiField label="资源名称 *">
        <label class="ui-control" :class="{ 'collect-control--invalid': siteErrors.name }">
          <input ref="siteNameInput" v-model="site.name" class="ui-control__native" placeholder="输入采集站名称"
                 aria-label="资源名称" aria-required="true" :aria-invalid="!!siteErrors.name"
                 :aria-describedby="siteErrors.name ? 'collect-name-error' : undefined"
                 @input="site.name.trim() && (siteErrors.name = '')"/>
        </label>
        <p v-if="siteErrors.name" id="collect-name-error" class="collect-field-error" role="alert">{{ siteErrors.name }}</p>
      </UiField>
      <UiField label="接口地址 *">
        <label class="ui-control" :class="{ 'collect-control--invalid': siteErrors.uri }">
          <input ref="siteUriInput" v-model="site.uri" class="ui-control__native" placeholder="资源采集链接, 本站只采集综合资源或 m3u8 资源"
                 aria-label="接口地址" aria-required="true" :aria-invalid="!!siteErrors.uri"
                 :aria-describedby="siteErrors.uri ? 'collect-uri-error' : undefined"
                 @input="site.uri.trim() && (siteErrors.uri = '')"/>
        </label>
        <p v-if="siteErrors.uri" id="collect-uri-error" class="collect-field-error" role="alert">{{ siteErrors.uri }}</p>
      </UiField>
      <UiField label="间隔时长" hint="单次采集请求的时间间隔, 0 为不限制">
        <UiNumber v-model="site.interval" :min="0" :step="100" unit="ms"/>
      </UiField>
      <UiField label="接口类型">
        <UiRadioGroup v-model="site.resultModel" :options="resultModels"/>
      </UiField>
      <UiField label="资源类型">
        <UiRadioGroup v-model="site.collectType" :options="collectTypes"/>
      </UiField>
      <UiField label="站点权重" hint="同一时间只能有一个采集主站">
        <UiRadioGroup v-model="site.grade" :options="grades" @change="restrict"/>
      </UiField>
      <UiField label="图片同步" hint="仅主站可开启">
        <UiSwitch v-model="site.syncPictures" :disabled="site.grade != 0" active-text="开启" inactive-text="关闭"/>
      </UiField>
      <UiField label="是否启用">
        <UiSwitch v-model="site.state" active-text="启用" inactive-text="禁用"/>
      </UiField>
      <template #footer>
        <UiButton :loading="busy.test" @click="apiTest">测试接口</UiButton>
        <span class="grow"/>
        <UiButton @click="siteDialog.open = false">取消</UiButton>
        <UiButton variant="primary" :loading="busy.save" @click="saveSite">{{ siteDialog.isEdit ? '保存' : '添加' }}</UiButton>
      </template>
    </UiDialog>

    <!-- 一键采集 -->
    <UiDialog v-model="batch.open" title="多资源站一键采集" width="480px">
      <UiField label="执行站点">
        <UiSelect v-model="batch.ids" :options="options" label-key="name" value-key="id" multiple :max-tags="3"
                  placeholder="选择要采集的站点"/>
      </UiField>
      <UiField label="采集时长" hint="采集最近 x 小时更新的影片, 负数表示采集全部">
        <UiNumber v-model="batch.time" :step="1" unit="小时"/>
      </UiField>
      <template #footer>
        <UiButton @click="batch.open = false">取消</UiButton>
        <UiButton variant="primary" :disabled="!batch.ids.length" @click="startBatchCollect">确认执行</UiButton>
      </template>
    </UiDialog>

    <!-- 采集站分类映射 -->
    <UiDialog v-model="mapping.open" :title="`分类映射 · ${mapping.name}`" width="760px">
      <div v-if="mapping.loading" class="map-empty subtle">正在获取采集站分类…</div>
      <template v-else-if="mapping.data">
        <p v-if="mapping.data.warning" class="map-note map-note--warn">{{ mapping.data.warning }}</p>
        <p v-if="mapping.data.grade == 1" class="map-note">
          该站是<b>附属站点</b>, 只采集播放地址, 影片分类以主站为准, 因此只有「不采集」设置生效。
        </p>
        <template v-else>
          <p v-if="!mapping.data.local.length" class="map-note map-note--warn">
            本站还没有影视分类。可以直接用该采集站的分类初始化本站分类, 之后再按需调整映射。
          </p>
          <p v-else class="map-note">
            「自动匹配」按名称对应本站分类 (如「动作」「动作片」视为同一分类)。没有匹配到本站分类、或对应本站分类已隐藏的,
            该分类影片不会入库。设为「不采集」的一级分类, 其下所有子分类都不采集。
          </p>
        </template>
        <p v-if="!mapping.data.saved" class="map-note subtle">该站还没有保存过映射, 当前为自动匹配结果, 保存后按分类逐个采集。</p>

        <div v-if="mapping.data.remote.length" class="map-toolbar">
          <span class="subtle">共 {{ mapping.data.remote.length }} 个分类, 采集 {{ collectCount }} 个</span>
          <span class="grow"/>
          <UiButton size="sm" @click="setAllSkip(false)">全部采集</UiButton>
          <UiButton size="sm" @click="setAllSkip(true)">全部不采集</UiButton>
        </div>
        <UiTable :columns="mapColumns" :data="mapping.data.remote" row-key="remoteId" max-height="52vh"
                 empty-text="采集站没有返回分类">
          <template #cell-remoteName="{ row }">
            <span class="map-name" :class="{ 'map-name--child': isChild(row), 'is-off': isOff(row) }">
              {{ row.remoteName }}
              <span class="admin-mono subtle map-id">#{{ row.remoteId }}</span>
              <UiTag v-if="row.new" type="info">新增</UiTag>
            </span>
          </template>
          <template #cell-localId="{ row }">
            <span v-if="mapping.data!.grade == 1" class="subtle">以主站为准</span>
            <span v-else-if="!row.leaf" class="subtle">按子分类映射</span>
            <span v-else class="map-local">
              <UiSelect v-model="row.localId" :options="rowOptions(row)" size="sm" filterable :disabled="isOff(row)"/>
              <UiTag v-if="!isOff(row) && unmapped(row)" type="warning">不入库</UiTag>
            </span>
          </template>
          <template #cell-skip="{ row }">
            <UiSwitch v-if="parentSkipped(row)" :model-value="true" disabled title="上级分类已设为不采集"/>
            <UiSwitch v-else v-model="row.skip"/>
          </template>
        </UiTable>
      </template>
      <div v-else class="map-empty subtle">{{ mapping.error || '暂无数据' }}</div>
      <template #footer>
        <UiButton v-if="mapping.data && mapping.data.grade == 0 && !mapping.data.local.length" icon="layers"
                  :loading="mapping.initing" @click="initLocalCategory">用该站分类初始化本站分类</UiButton>
        <span class="grow"/>
        <UiButton @click="mapping.open = false">取消</UiButton>
        <UiButton variant="primary" :loading="mapping.saving" :disabled="!mapping.data?.remote.length"
                  @click="saveMapping">保存映射</UiButton>
      </template>
    </UiDialog>

    <!-- 危险操作: 需要输入密码 -->
    <UiDialog v-model="danger.open" :title="danger.mode === 'clear' ? '清除所有影视数据' : '清除影片数据并重新采集'"
              width="460px" @close="danger.password = ''">
      <p class="danger-tip">
        {{ danger.mode === 'clear' ? '将删除全部已采集的影片, 此操作不可恢复。' : '将删除全部已采集的影片, 然后从启用的采集站重新全量采集。' }}
      </p>
      <form id="danger-form" @submit.prevent="runDanger">
        <UiField label="确认密码">
          <UiInput v-model="danger.password" type="password" autocomplete="current-password" placeholder="输入当前账户密码"/>
        </UiField>
      </form>
      <template #footer>
        <UiButton @click="danger.open = false">取消</UiButton>
        <UiButton variant="danger" native-type="submit" form="danger-form">确认执行</UiButton>
      </template>
    </UiDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { ApiGet, ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import {
  UiButton, UiDialog, UiField, UiIcon, UiInput, UiNumber, UiPageHead, UiRadioGroup, UiSelect, UiSwitch, UiTable, UiTag,
} from '@/components/ui'
import type { UiColumn } from '@/components/ui'

const columns: UiColumn[] = [
  { key: 'name', label: '资源名称' },
  { key: 'uri', label: '资源站', minWidth: '200px' },
  { key: 'resultModel', label: '数据类型', align: 'center' },
  { key: 'collectType', label: '资源类型', align: 'center' },
  { key: 'grade', label: '站点权重', align: 'center' },
  { key: 'interval', label: '采集间隔', align: 'center' },
  { key: 'syncPictures', label: '同步图片', align: 'center' },
  { key: 'state', label: '启用', align: 'center' },
  { key: 'cd', label: '采集方式', minWidth: '120px' },
  { key: 'actions', label: '操作', align: 'center' },
]

const collectDuration = [
  { value: 24, label: '采集今日' },
  { value: 24 * 7, label: '采集本周' },
  { value: -1, label: '采集全部' },
]
const resultModels = [
  { label: 'JSON', value: 0 },
  { label: 'XML', value: 1 },
]
const COLLECT_TYPES = ['视频', '文章', '演员', '角色', '网站']
const collectTypes = COLLECT_TYPES.map((label, value) => ({ label, value, disabled: value !== 0 }))
const grades = [
  { label: '主站点', value: 0 },
  { label: '附属站点', value: 1 },
]
const typeText = (t: number) => COLLECT_TYPES[t] ?? '未知'

const loading = ref(false)
const siteList = ref<any[]>([])
const options = ref<any[]>([])
const busy = reactive({ test: false, save: false })
const hasMaster = computed(() => siteList.value.some((s) => s.grade == 0 && s.state))

// ---------------------------- 列表 ----------------------------
const getCollectList = () => {
  loading.value = true
  ApiGet('/manage/collect/list').then((resp: any) => {
    if (resp.code === 0) {
      // 保留用户已选的采集方式, 刷新列表时不重置
      const prev = new Map(siteList.value.map((s) => [s.id, s.cd]))
      siteList.value = (resp.data || []).map((item: any) => ({ ...item, cd: prev.get(item.id) ?? 24 }))
    } else {
      toast.error(resp.msg)
    }
  }).finally(() => (loading.value = false))
}

const startTask = async (row: any) => {
  if (siteBusy(row.id)) return
  starting.value.add(row.id)
  try {
    const resp = await ApiPost('/manage/spider/start', { id: row.id, time: row.cd, batch: false })
    if (toast.result(resp)) {
      getCollectList()
      watchProgress([row.id])
      await fetchProgress()
    }
  } catch {
    // 请求层已提示网络错误
  } finally {
    starting.value.delete(row.id)
  }
}

// ---------------------------- 采集进度 ----------------------------
type Task = {
  id: string, taskToken?: string, name: string, hour: number,
  status: 'running' | 'stopping' | 'stopped' | 'success' | 'partial' | 'failed', stage: string,
  total: number, done: number, failed: number, skipped: number, message: string, startAt: number, endAt: number,
}
const STATUS: Record<string, { text: string, tag: 'accent' | 'success' | 'warning' | 'danger' }> = {
  running: { text: '采集中', tag: 'accent' },
  stopping: { text: '正在停止', tag: 'warning' },
  stopped: { text: '已停止', tag: 'accent' },
  success: { text: '已完成', tag: 'success' },
  partial: { text: '部分失败', tag: 'warning' },
  failed: { text: '失败', tag: 'danger' },
}
const tasks = ref<Task[]>([])
const isActive = (t: Task) => t.status === 'running' || t.status === 'stopping'
// 有 token 时绝不降级到 startAt，避免同一秒重开任务时混淆轮次。
const taskKey = (t: Task) => JSON.stringify([t.id, t.taskToken ? 'token' : 'startAt', t.taskToken || t.startAt])
const sameTask = (a: Task, b: Task) => taskKey(a) === taskKey(b)
const starting = ref(new Set<string>())
const stopPending = ref(new Set<string>())
const siteBusy = (id: string) => starting.value.has(id) || tasks.value.some((t) => t.id === id && isActive(t))
const runningCount = computed(() => tasks.value.filter(isActive).length)
const now = ref(Date.now())
let pollTimer: ReturnType<typeof setTimeout> | null = null
let pollGeneration = 0
let progressVersion = 0
let disposed = false
// 记录上一轮仍在执行的任务轮次，用于判断任务何时结束并弹出提醒。
let lastRunning = new Set<string>()
// 首次轮询前就结束也能提醒；排除启动前的旧任务，兼容旧进度的 startAt。
const started = new Map<string, { since: number, previousKey?: string }>()

const hourText = (h: number) => (h < 0 ? '全量采集' : `最近 ${h} 小时`)
const percent = (t: Task) => (t.total > 0 ? Math.min(100, Math.round(((t.done + t.failed) / t.total) * 100)) : 0)
const barPart = (t: Task, n: number) => (t.total > 0 ? Math.min(100, (n / t.total) * 100) : 0)
const elapsed = (t: Task) => {
  const end = t.endAt ? t.endAt * 1000 : now.value
  const s = Math.max(0, Math.round((end - t.startAt * 1000) / 1000))
  return s < 60 ? `${s}s` : `${Math.floor(s / 60)}m${String(s % 60).padStart(2, '0')}s`
}

const notifyFinished = (list: Task[]) => {
  for (const t of list) {
    const pending = started.get(t.id)
    const fresh = pending !== undefined && t.startAt >= pending.since && taskKey(t) !== pending.previousKey
    if (fresh) started.delete(t.id)
    if (isActive(t)) continue
    if (!fresh && !lastRunning.has(taskKey(t))) continue
    if (t.status === 'success') toast.success(`「${t.name}」采集完成, 共 ${t.done} 页`, 4000)
    else if (t.status === 'stopped') toast.info(`「${t.name}」本次采集已停止，已采集数据保留`, 4000)
    else if (t.status === 'partial') toast.warning(`「${t.name}」采集完成, ${t.failed} 页失败`, 6000)
    else toast.error(`「${t.name}」采集失败: ${t.message}`, 8000)
  }
  lastRunning = new Set(list.filter(isActive).map(taskKey))
}

const fetchProgress = () => {
  const version = ++progressVersion
  return ApiGet('/manage/spider/progress').then((resp: any) => {
    if (disposed || version !== progressVersion || resp.code !== 0) return
    const list: Task[] = resp.data || []
    notifyFinished(list)
    tasks.value = list
    now.value = Date.now()
    list.forEach(scheduleAutoClose)
  }).catch(() => {
    // 请求层已提示网络错误；保留当前任务，下一轮继续刷新。
  })
}

const stopTask = async (t: Task) => {
  const key = taskKey(t)
  if (t.status !== 'running' || stopPending.value.has(key)) return
  if (!t.taskToken) return toast.warning('缺少任务标识，请刷新进度后再停止')
  stopPending.value.add(key)
  try {
    if (!(await confirm({
      title: '停止本次采集',
      message: `确认停止「${t.name}」本次采集？已采集数据将保留，停止需等待在途页完成。本次任务停止后不能恢复，可重新发起采集；不会禁用站点，也不影响未来定时采集。`,
      confirmText: '停止本次采集', danger: true,
    }))) return
    const current = tasks.value.find((x) => sameTask(x, t))
    if (!current || current.status !== 'running') return
    const resp: any = await ApiPost('/manage/spider/stop', { id: t.id, taskToken: t.taskToken })
    if (resp.code !== 0) {
      toast.error(resp.msg)
      watchProgress()
      return
    }
    // 使停止前发出的进度响应失效；只更新本轮，绝不覆盖新任务或终态。
    ++progressVersion
    const latest = tasks.value.find((x) => sameTask(x, t))
    if (latest?.status === 'running') latest.status = 'stopping'
    toast.info('已提交停止请求，等待在途页完成')
    watchProgress()
  } catch {
    // 网络失败也刷新进度，停止请求可能已由后端接收。
    watchProgress()
  } finally {
    stopPending.value.delete(key)
  }
}

// 关闭已结束的任务进度；无 token 的旧进度不发送不安全的站点级删除请求。
const removeTask = (t: Task) => {
  const current = tasks.value.find((x) => sameTask(x, t))
  if (!current || isActive(current)) return
  if (!t.taskToken) return toast.warning('缺少任务标识，请刷新进度后再关闭')
  ApiGet('/manage/spider/progress/del', { id: t.id, taskToken: t.taskToken }).then((resp: any) => {
    if (resp.code !== 0) return toast.error(resp.msg)
    ++progressVersion
    tasks.value = tasks.value.filter((x) => !sameTask(x, t))
  }).catch(() => {
    // 请求层已提示网络错误
  })
}

// 仅成功任务自动关闭；停止、失败或部分失败的任务保留，由用户手动关闭。
const AUTO_CLOSE_MS = 5000
const autoClose = new Map<string, ReturnType<typeof setTimeout>>()
const scheduleAutoClose = (t: Task) => {
  const key = taskKey(t)
  if (t.status !== 'success' || !t.taskToken || !t.endAt || autoClose.has(key)) return
  const wait = Math.max(0, AUTO_CLOSE_MS - (Date.now() - t.endAt * 1000))
  autoClose.set(key, setTimeout(() => {
    const cur = tasks.value.find((x) => x.id === t.id)
    if (cur && sameTask(cur, t) && cur.status === 'success') removeTask(cur)
  }, wait))
}

// 有任务执行时每 2 秒刷新一次进度, 全部结束后停止轮询
const watchProgress = (ids: string[] = []) => {
  if (disposed) return
  const generation = ++pollGeneration
  const since = Math.floor(Date.now() / 1000) - 2
  ids.forEach((id) => {
    const previous = tasks.value.find((t) => t.id === id)
    started.set(id, { since, previousKey: previous ? taskKey(previous) : undefined })
  })
  if (pollTimer) clearTimeout(pollTimer)
  const tick = () => {
    fetchProgress().finally(() => {
      if (disposed || generation !== pollGeneration) return
      pollTimer = runningCount.value > 0 ? setTimeout(tick, 2000) : null
    })
  }
  // 稍作延迟, 让后台任务先登记进度
  pollTimer = setTimeout(tick, 400)
}

onBeforeUnmount(() => {
  disposed = true
  ++pollGeneration
  ++progressVersion
  if (pollTimer) clearTimeout(pollTimer)
  autoClose.forEach((timer) => clearTimeout(timer))
})

// ---------------------------- 分类映射 ----------------------------
type RemoteRule = {
  remoteId: number, remotePid: number, remoteName: string, localId: number, skip: boolean,
  autoId: number, leaf: boolean, new: boolean,
}
type LocalCategory = { id: number, pid: number, name: string, label: string, show: boolean }
type MappingData = {
  sourceId: string, grade: number, saved: boolean, updatedAt: number, warning: string,
  remote: RemoteRule[], local: LocalCategory[],
}
const mapColumns: UiColumn[] = [
  { key: 'remoteName', label: '采集站分类', minWidth: '180px' },
  { key: 'localId', label: '本站分类', minWidth: '260px' },
  { key: 'skip', label: '不采集', align: 'center' },
]
const mapping = reactive({
  open: false, id: '', name: '', loading: false, saving: false, initing: false, error: '',
  data: null as MappingData | null,
})
// 每行的下拉选项在加载时生成一次, 避免每次渲染重新创建
const optionCache = new Map<number, { value: number, label: string }[]>()

const byRemoteId = computed(() => new Map((mapping.data?.remote ?? []).map((r) => [r.remoteId, r])))
const localById = computed(() => new Map((mapping.data?.local ?? []).map((c) => [c.id, c])))
const isChild = (r: RemoteRule) => r.remotePid !== 0 && r.remotePid !== r.remoteId && byRemoteId.value.has(r.remotePid)
const parentSkipped = (r: RemoteRule) => isChild(r) && !!byRemoteId.value.get(r.remotePid)?.skip
const isOff = (r: RemoteRule) => r.skip || parentSkipped(r)
// 主站末级分类没有对应到可见的本站分类时, 影片不会入库
const unmapped = (r: RemoteRule) => {
  const c = localById.value.get(r.localId || r.autoId)
  return !c || !c.show
}
const collectCount = computed(() => (mapping.data?.remote ?? []).filter((r) => r.leaf && !isOff(r)).length)

const rowOptions = (r: RemoteRule) => {
  let list = optionCache.get(r.remoteId)
  if (!list) {
    const local = mapping.data?.local ?? []
    const auto = localById.value.get(r.autoId)
    list = [
      { value: 0, label: auto ? `自动匹配: ${auto.label}${auto.show ? '' : ' (已隐藏)'}` : '自动匹配: 未匹配到' },
      ...local.map((c) => ({ value: c.id, label: c.show ? c.label : `${c.label} (已隐藏)` })),
    ]
    optionCache.set(r.remoteId, list)
  }
  return list
}

const setAllSkip = (skip: boolean) => mapping.data?.remote.forEach((r) => (r.skip = skip))

const loadMapping = () => {
  mapping.loading = true
  mapping.error = ''
  optionCache.clear()
  return ApiGet('/manage/collect/category', { id: mapping.id }).then((resp: any) => {
    if (resp.code === 0) {
      mapping.data = resp.data
    } else {
      mapping.data = null
      mapping.error = resp.msg
      toast.error(resp.msg)
    }
  }).finally(() => (mapping.loading = false))
}

const openMapping = (row: any) => {
  mapping.id = row.id
  mapping.name = row.name
  mapping.data = null
  mapping.open = true
  loadMapping()
}

const initLocalCategory = () => {
  mapping.initing = true
  ApiGet('/manage/collect/category/init', { id: mapping.id }).then((resp: any) => {
    if (toast.result(resp)) loadMapping()
  }).finally(() => (mapping.initing = false))
}

const saveMapping = () => {
  if (!mapping.data) return
  const rules = mapping.data.remote.map(({ remoteId, remotePid, remoteName, localId, skip }) =>
    ({ remoteId, remotePid, remoteName, localId: localId || 0, skip }))
  mapping.saving = true
  ApiPost('/manage/collect/category/save', { id: mapping.id, rules }).then((resp: any) => {
    if (toast.result(resp)) mapping.open = false
  }).finally(() => (mapping.saving = false))
}

const changeSourceState = (row: any) => {
  ApiPost('/manage/collect/change', { id: row.id, state: row.state, syncPictures: row.syncPictures }).then((resp: any) => {
    toast.result(resp)
    getCollectList()
  })
}

const delSourceSite = async (row: any) => {
  if (!(await confirm({ title: '删除采集站', message: `确认删除采集站「${row.name}」?`, danger: true, confirmText: '删除' }))) return
  ApiGet('/manage/collect/del', { id: row.id }).then((resp: any) => {
    if (toast.result(resp)) getCollectList()
  })
}

// ---------------------------- 添加 / 修改 ----------------------------
const blankSite = () => ({
  id: '', name: '', uri: '', resultModel: 0, grade: 1, collectType: 0, syncPictures: false, state: false, interval: 0,
})
const site = ref<any>(blankSite())
const siteDialog = reactive({ open: false, isEdit: false })
const siteErrors = reactive({ name: '', uri: '' })
const siteNameInput = ref<HTMLInputElement>()
const siteUriInput = ref<HTMLInputElement>()
const resetSiteErrors = () => { siteErrors.name = ''; siteErrors.uri = '' }

const openAdd = () => {
  resetSiteErrors()
  site.value = blankSite()
  siteDialog.isEdit = false
  siteDialog.open = true
}

const openEdit = (id: string) => {
  ApiGet('/manage/collect/find', { id }).then((resp: any) => {
    if (resp.code === 0) {
      resetSiteErrors()
      site.value = { ...blankSite(), ...resp.data }
      siteDialog.isEdit = true
      siteDialog.open = true
    } else {
      toast.error(resp.msg)
    }
  })
}

// 只有主站点才能开启图片同步
const restrict = () => {
  site.value.syncPictures = site.value.syncPictures && site.value.grade == 0
}

const apiTest = () => {
  busy.test = true
  ApiPost('/manage/collect/test', site.value).then((resp: any) => toast.result(resp)).finally(() => (busy.test = false))
}

const saveSite = () => {
  siteErrors.name = site.value.name.trim() ? '' : '请输入采集站名称'
  siteErrors.uri = site.value.uri.trim() ? '' : '请输入采集接口地址'
  if (siteErrors.name || siteErrors.uri) {
    const input = siteErrors.name ? siteNameInput.value : siteUriInput.value
    input?.focus()
    return
  }
  const url = siteDialog.isEdit ? '/manage/collect/update' : '/manage/collect/add'
  const payload = { ...site.value }
  if (!siteDialog.isEdit) delete payload.id
  busy.save = true
  ApiPost(url, payload).then((resp: any) => {
    if (toast.result(resp)) {
      siteDialog.open = false
      getCollectList()
    }
  }).finally(() => (busy.save = false))
}

// ---------------------------- 一键采集 ----------------------------
const batch = reactive({ open: false, ids: [] as string[], time: 0 })

const openBatch = () => {
  batch.ids = []
  batch.time = 0
  batch.open = true
  ApiGet('/manage/collect/options').then((resp: any) => {
    if (resp.code === 0) options.value = resp.data || []
    else toast.error(resp.msg)
  })
}

const startBatchCollect = async () => {
  const ids = [...batch.ids]
  if (!ids.length) return
  if (ids.some(siteBusy)) return toast.warning('所选站点有正在采集或停止中的任务，请等待结束后再试')
  ids.forEach((id) => starting.value.add(id))
  try {
    const resp = await ApiPost('/manage/spider/start', { ids, time: batch.time, batch: true })
    if (toast.result(resp)) {
      batch.open = false
      getCollectList()
      watchProgress(ids)
      await fetchProgress()
    }
  } catch {
    // 请求层已提示网络错误
  } finally {
    ids.forEach((id) => starting.value.delete(id))
  }
}

// ---------------------------- 清空 / 重新采集 ----------------------------
const danger = reactive({ open: false, mode: 'clear' as 'clear' | 'zero', password: '' })

const openDanger = (mode: 'clear' | 'zero') => {
  danger.mode = mode
  danger.password = ''
  danger.open = true
}

const runDanger = () => {
  if (!danger.password) return toast.error('操作失败, 请输入账户密码')
  const url = danger.mode === 'clear' ? '/manage/spider/clear' : '/manage/spider/zero'
  ApiGet(url, { password: danger.password }).then((resp: any) => {
    if (toast.result(resp)) {
      danger.open = false
      if (danger.mode === 'zero') watchProgress(siteList.value.filter((s) => s.state).map((s) => s.id))
    }
    danger.password = ''
  })
}

onMounted(() => {
  getCollectList()
  // 进入页面时恢复展示仍在执行或刚结束的采集任务
  watchProgress()
})
</script>

<style scoped>
.collect-control--invalid { border-color: var(--danger); }
.collect-control--invalid:focus-within { border-color: var(--danger); box-shadow: 0 0 0 3px color-mix(in srgb, var(--danger) 12%, transparent); }
.collect-field-error { color: var(--danger); font-size: 12px; line-height: 1.6; }
.collect-guide { margin-bottom: 18px; padding: 11px 14px; border-radius: var(--r-sm); background: var(--surface); font-size: 13px; color: var(--fg-muted); }
.collect-guide summary { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; cursor: pointer; list-style: none; }
.collect-guide summary::after { content: '+'; margin-left: auto; color: var(--fg-subtle); }
.collect-guide[open] summary::after { content: '−'; }
.collect-guide__hint { color: var(--fg-subtle); font-size: 12px; }
.collect-guide p { padding-top: 10px; line-height: 1.7; }
.collect-danger { margin-top: 28px; padding-top: 16px; border-top: 1px solid var(--line); font-size: 13px; }
.collect-danger summary { cursor: pointer; color: var(--danger); }
.collect-danger summary span { margin-left: 10px; font-size: 12px; color: var(--fg-subtle); }
.collect-danger__body { display: flex; flex-direction: column; align-items: flex-start; gap: 12px; padding-top: 12px; }
.collect-danger__body p { color: var(--fg-subtle); font-size: 12px; line-height: 1.7; }
.site-name {
  font-weight: 600;
  color: var(--fg);
}

.site-uri {
  max-width: 260px;
  color: var(--fg-subtle);
}

.site-uri:hover {
  color: var(--accent);
}

.tip {
  font-size: 12.5px;
}

.grow {
  flex: 1 1 auto;
}

.tasks {
  display: grid;
  gap: .6rem;
  margin-bottom: 1.25rem;
}

.tasks__head {
  display: flex;
  align-items: baseline;
  gap: .75rem;
}

.tasks__title {
  font-size: 14px;
  font-weight: 600;
  color: var(--fg);
}

.tasks__hint {
  font-size: 12px;
}

.task {
  padding: .75rem 1rem;
  border: 1px solid var(--line);
  border-radius: var(--r-md);
  background: var(--bg-elevated);
}

.task--failed {
  border-color: color-mix(in srgb, var(--danger) 35%, transparent);
}

.task--partial {
  border-color: color-mix(in srgb, var(--warning) 35%, transparent);
}

.task__row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: .4rem .75rem;
  font-size: 13px;
}

.task__name {
  font-weight: 600;
  color: var(--fg);
}

.task__stage,
.task__time {
  font-size: 12px;
}

.task__count {
  font-size: 12.5px;
  color: var(--fg-muted);
}

.task__bar {
  display: flex;
  height: 6px;
  margin-top: .6rem;
  overflow: hidden;
  border-radius: var(--r-full);
  background: var(--surface-2);
}

.task__bar-ok,
.task__bar-fail {
  height: 100%;
  transition: width .4s var(--ease);
}

.task__bar-ok {
  background: var(--accent);
}

.task--success .task__bar-ok {
  background: var(--success);
}

.task__bar-fail {
  background: var(--danger);
}

.task__msg {
  margin-top: .5rem;
  font-size: 12.5px;
  line-height: 1.5;
  color: var(--danger);
  word-break: break-all;
}

.task--partial .task__msg {
  color: var(--warning);
}

.task__msg--ok {
  color: var(--fg-subtle);
}

.task__close {
  display: inline-grid;
  place-items: center;
  width: 24px;
  height: 24px;
  margin-right: -.35rem;
  color: var(--fg-subtle);
  border: 0;
  border-radius: var(--r-sm);
  background: transparent;
  cursor: pointer;
}

.task__close:hover {
  color: var(--fg);
  background: var(--surface-2);
}

.task__close:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}

.map-note {
  margin-bottom: .75rem;
  padding: .6rem .8rem;
  font-size: 12.5px;
  line-height: 1.6;
  border-radius: var(--r-sm);
  background: var(--surface-2);
}

.map-note--warn {
  color: var(--warning);
  background: color-mix(in srgb, var(--warning) 8%, transparent);
}

.map-toolbar {
  display: flex;
  align-items: center;
  gap: .5rem;
  margin-bottom: .6rem;
  font-size: 12.5px;
}

.map-name {
  display: inline-flex;
  align-items: center;
  gap: .4rem;
  font-weight: 600;
  color: var(--fg);
}

.map-name--child {
  padding-left: 1.25rem;
  font-weight: 400;
}

.map-name.is-off {
  color: var(--fg-subtle);
  text-decoration: line-through;
}

.map-id {
  font-size: 11.5px;
  font-weight: 400;
}

.map-local {
  display: flex;
  align-items: center;
  gap: .5rem;
}

.map-local > :first-child {
  flex: 1 1 auto;
  min-width: 0;
}

.map-empty {
  padding: 2.5rem 0;
  text-align: center;
  font-size: 13px;
}

.master-tip {
  display: flex;
  align-items: flex-start;
  gap: .5rem;
  margin-bottom: 1.25rem;
  padding: .7rem .9rem;
  font-size: 13px;
  line-height: 1.6;
  color: var(--warning);
  border: 1px solid color-mix(in srgb, var(--warning) 30%, transparent);
  border-radius: var(--r-md);
  background: color-mix(in srgb, var(--warning) 8%, transparent);
}

.master-tip .ui-icon {
  margin-top: .2rem;
}

.danger-tip {
  margin-bottom: 1rem;
  padding: .65rem .85rem;
  font-size: 13px;
  color: var(--danger);
  border-radius: var(--r-sm);
  background: color-mix(in srgb, var(--danger) 8%, transparent);
}
</style>
