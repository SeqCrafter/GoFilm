<template>
  <div class="page">
    <UiPageHead :title="isEdit ? '编辑影片' : '添加影片'" :desc="isEdit ? `影片 ID：${targetMid} · ID 不可修改` : '手动录入影片，影片 ID 由后端自动生成'">
      <RouterLink to="/admin/film" class="ui-btn">返回影片列表</RouterLink>
    </UiPageHead>
    <p v-if="loading" class="subtle" role="status">正在读取影片原始信息…</p>
    <p v-else-if="loadError" role="alert">{{ loadError }} <UiButton size="sm" @click="loadFilm">重新加载</UiButton></p>
    <form v-else class="panel add-form" @submit.prevent="submitFilm">
      <p v-if="isEdit" class="edit-notice">手工修改可能被后续采集覆盖。采集来源仅在确认后补录，不会自动推断历史影片来源。</p>
      <fieldset class="add-fields" :disabled="saving || uploading">
      <section class="add-section">
        <h2 class="add-section__title">基本信息</h2>
        <div class="admin-form">
          <UiField label="影片分类">
            <UiSelect v-model="currentClass" :options="categories" label-key="label" value-key="id" filterable
                      :empty-value="'0'" placeholder="选择影片分类" @change="changeClass"/>
          </UiField>
          <UiField v-if="isEdit" label="采集资源站" hint="保持未知或确认补录；不按播放源名称猜测">
            <UiSelect v-model="form.sourceId" :options="sourceOptions" label-key="name" value-key="id" :empty-value="''"/>
          </UiField>
          <UiField label="影片名称">
            <UiInput v-model="form.name" placeholder="必填" clearable/>
          </UiField>
          <UiField label="影片别名">
            <UiInput v-model="form.subTitle" placeholder="可留空" clearable/>
          </UiField>
          <UiField label="英文片名">
            <UiInput v-model="form.enName" placeholder="可留空" clearable/>
          </UiField>
          <UiField label="首字母">
            <UiInput v-model="form.initial" placeholder="检索首字母, 大写" clearable/>
          </UiField>
          <UiField label="剧情标签" class="is-full">
            <UiInput v-model="form.classTag" placeholder="多个标签以逗号分隔: 奇幻,校园,爱情" clearable/>
          </UiField>
          <UiField label="更新状态">
            <UiInput v-model="form.remarks" placeholder="完结 / HD / 更新至 xx 集" clearable/>
          </UiField>
          <UiField label="影片状态">
            <UiInput v-model="form.state" placeholder="正片 / 预告片" clearable/>
          </UiField>
        </div>
      </section>

      <section class="add-section">
        <h2 class="add-section__title">演职与发行</h2>
        <div class="admin-form">
          <UiField label="导演">
            <UiInput v-model="form.director" placeholder="多个名称以逗号分隔" clearable/>
          </UiField>
          <UiField label="主演">
            <UiInput v-model="form.actor" placeholder="多个名称以逗号分隔" clearable/>
          </UiField>
          <UiField label="编剧">
            <UiInput v-model="form.writer" placeholder="多个名称以逗号分隔" clearable/>
          </UiField>
          <UiField label="上映时间">
            <UiInput v-model="form.releaseDate" placeholder="YYYY-MM-DD" clearable/>
          </UiField>
          <UiField label="地区">
            <UiInput v-model="form.area" placeholder="例: 大陆" clearable/>
          </UiField>
          <UiField label="语言">
            <UiInput v-model="form.language" placeholder="例: 国语" clearable/>
          </UiField>
          <UiField label="年份">
            <UiInput v-model="form.year" placeholder="YYYY" clearable/>
          </UiField>
          <UiField label="豆瓣 ID">
            <UiInput v-model="form.dbId" placeholder="可留空" clearable/>
          </UiField>
          <UiField label="豆瓣评分">
            <UiInput v-model="form.dbScore" placeholder="例: 8.6" clearable/>
          </UiField>
          <UiField label="影片热度">
            <UiInput v-model="form.hits" placeholder="播放数，默认 0" clearable/>
          </UiField>
          <UiField v-if="isEdit" label="更新时间">
            <UiInput v-model="form.updateTime" placeholder="YYYY-MM-DD HH:mm:ss"/>
          </UiField>
          <UiField v-if="isEdit" label="添加时间戳">
            <UiInput v-model="form.addTime" placeholder="Unix 秒时间戳"/>
          </UiField>
        </div>
      </section>

      <section class="add-section">
        <h2 class="add-section__title">海报与播放</h2>
        <div class="admin-form">
          <UiField label="影片海报" class="is-full">
            <div class="poster-row">
              <img v-if="form.picture" class="admin-thumb poster-preview" :src="form.picture" alt=""
                   @click="Preview([form.picture])"/>
              <div class="admin-inline">
                <UiInput v-model="form.picture" placeholder="图片 URL, 或点击右侧上传" clearable/>
                <UiUpload :loading="uploading" @file="onUpload"/>
              </div>
            </div>
          </UiField>
          <UiField v-if="!isEdit" label="播放来源" class="is-full">
            <UiInput v-model="playFrom" placeholder="播放源名称, 例: xxm3u8" clearable/>
          </UiField>
          <UiField label="剧情简介" class="is-full">
            <UiInput v-model="form.content" type="textarea" :rows="3" placeholder="影片剧情描述"/>
          </UiField>
          <UiField v-if="isEdit" label="简短介绍" class="is-full">
            <UiInput v-model="form.blurb" type="textarea" :rows="2"/>
          </UiField>
          <UiField v-if="isEdit" label="播放地址" class="is-full" :hint="`最大播放组集数：${maxEpisodes}；每组名称和地址独立保存，不合并或丢弃线路`">
            <PlaybackGroups v-model="form.playList" v-model:names="form.playFrom"/>
          </UiField>
          <UiField v-if="isEdit" label="下载来源" class="is-full">
            <UiInput v-model="form.DownFrom" clearable/>
          </UiField>
          <UiField v-if="isEdit" label="下载地址" class="is-full">
            <PlaybackGroups v-model="form.downloadList" download/>
          </UiField>
          <UiField v-if="!isEdit" label="播放地址" class="is-full" hint="每集格式 名称$地址, 多集以 # 分隔">
            <UiInput v-model="form.playLink" type="textarea" :rows="4"
                     placeholder="第01集$https://xxx/index.m3u8#第02集$https://xxx/index.m3u8"/>
          </UiField>
        </div>
      </section>

      </fieldset>
      <div class="add-foot">
        <UiButton :disabled="saving" @click="isEdit ? reloadFilm() : resetForm()">{{ isEdit ? '重新加载' : '清空信息' }}</UiButton>
        <UiButton variant="primary" native-type="submit" :loading="saving">{{ isEdit ? '保存修改' : '添加影片' }}</UiButton>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate, useRoute } from 'vue-router'
import PlaybackGroups, { type PlayItem } from './PlaybackGroups.vue'
import { ApiGet, ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { uploadImage } from '@/utils/upload'
import { Preview } from '@/utils/preview'
import { UiButton, UiField, UiInput, UiPageHead, UiSelect, UiUpload } from '@/components/ui'

// 字段名与后端 FilmDetailVo 的 json tag 保持一致
const blankForm = () => ({
  id: '', mid: '', sourceId: '', revision: 0,
  cid: '0',
  pid: '0',
  cName: '',
  name: '',
  picture: '',
  subTitle: '',
  enName: '',
  initial: '',
  classTag: '',
  actor: '',
  director: '',
  writer: '',
  content: '',
  remarks: '',
  releaseDate: '',
  area: '',
  language: '',
  year: '',
  state: '',
  dbId: '',
  dbScore: '',
  hits: '',
  blurb: '', updateTime: '', addTime: '', DownFrom: '',
  playFrom: [] as string[], playList: [] as PlayItem[][], downloadList: [] as PlayItem[][],
  playLink: '',
})

const form = ref(blankForm())
const playFrom = ref('')
const currentClass = ref('0')
const categories = ref<any[]>([])
const saving = ref(false)
const uploading = ref(false)
const route = useRoute()
const targetMid = computed(() => String(route.params.mid || ''))
const isEdit = computed(() => !!targetMid.value)
const loading = ref(false)
const loadError = ref('')
const sources = ref<{ id: string, name: string }[]>([])
const sourceOptions = computed(() => {
  const list = [{ id: '', name: '来源未知／手动添加' }, ...sources.value]
  if (form.value.sourceId && !list.some((s) => s.id === form.value.sourceId)) {
    list.push({ id: form.value.sourceId, name: `已删除资源站（${form.value.sourceId}）` })
  }
  return list
})
const maxEpisodes = computed(() => form.value.playList.reduce((max, g) => Math.max(max, g.length), 0))
let original = ''
const currentState = () => JSON.stringify({ form: form.value, playFrom: playFrom.value })
const dirty = computed(() => !!original && currentState() !== original)
let loadSequence = 0

const changeClass = (id: any) => {
  const c = categories.value.find((item) => String(item.id) === String(id))
  form.value.cid = String(c?.id ?? '0')
  form.value.pid = String(c?.pid ?? '0')
  form.value.cName = c?.name ?? ''
}

const onUpload = async (file: File) => {
  uploading.value = true
  const url = await uploadImage(file)
  uploading.value = false
  if (url) form.value.picture = url
}

const toInt = (v: number | string) => {
  const n = Number(v)
  return Number.isFinite(n) ? Math.trunc(n) : 0
}

const addFilm = () => {
  const f = form.value
  if (!f.cid || f.cid === '0') return toast.error('请选择影片分类')
  if (!f.name.trim()) return toast.error('影片名称不能为空')
  if (!f.playLink.trim()) return toast.error('播放地址不能为空')
  saving.value = true
  ApiPost('/manage/film/add', {
    ...f,
    id: undefined,
    cid: toInt(f.cid), pid: toInt(f.pid),
    dbId: toInt(f.dbId),
    hits: toInt(f.hits),
    playFrom: playFrom.value.trim() ? [playFrom.value.trim()] : [],
  }).then((resp: any) => {
    if (toast.result(resp)) {
      form.value = blankForm()
      playFrom.value = ''
      currentClass.value = '0'
      original = currentState()
    }
  }).finally(() => (saving.value = false))
}

const resetForm = async () => {
  if (!(await confirm({ title: '清空信息', message: '确认清空已填写的影片信息?' }))) return
  form.value = blankForm()
  playFrom.value = ''
  currentClass.value = '0'
  original = currentState()
}

const setCategories = (tree: any) => {
  const list: any[] = []
  const visit = (nodes: any[], path: string[] = []) => {
    for (const c of nodes || []) {
      const names = [...path, c.name]
      if (c.children?.length) visit(c.children, names)
      else list.push({ ...c, id: String(c.id), pid: String(c.pid ?? '0'), label: names.join(' / ') })
    }
  }
  visit(tree?.children || [])
  categories.value = list
}
const loadFilm = async () => {
  const seq = ++loadSequence
  const mid = targetMid.value
  loading.value = true
  loadError.value = ''
  try {
    if (mid) {
      const resp: any = await ApiGet('/manage/film/detail', { id: mid })
      if (seq !== loadSequence) return
      if (resp.code !== 0) { loadError.value = resp.msg || '影片读取失败'; return }
      const film = resp.data.film
      form.value = { ...blankForm(), ...film, playList: film.playList || [], playFrom: film.playFrom || [], downloadList: film.downloadList || [] }
      for (const key of ['id', 'mid', 'cid', 'pid', 'dbId', 'hits', 'addTime'] as const) form.value[key] = String(film[key] ?? '0')
      sources.value = resp.data.sources || []
      setCategories(resp.data.categories)
      currentClass.value = form.value.cid
    } else {
      form.value = blankForm()
      playFrom.value = ''
      currentClass.value = '0'
      const resp: any = await ApiGet('/manage/film/class/tree')
      if (seq !== loadSequence) return
      if (resp.code !== 0) { loadError.value = resp.msg || '分类读取失败'; return }
      setCategories(resp.data)
    }
    original = currentState()
  } catch {
    if (seq === loadSequence) loadError.value = '无法读取信息，请稍后重试'
  } finally {
    if (seq === loadSequence) loading.value = false
  }
}
const reloadFilm = async () => {
  if (dirty.value && !(await confirm({ title: '重新加载', message: '重新加载会放弃尚未保存的修改，是否继续？' }))) return
  await loadFilm()
}
const saveEdit = async () => {
  const f = form.value
  if (!f.name.trim()) return toast.error('影片名称不能为空')
  if (!f.cid || f.cid === '0') return toast.error('请选择影片分类')
  for (const key of ['dbId', 'hits', 'addTime'] as const) {
    if (f[key] !== '' && !/^\d+$/.test(f[key])) return toast.error('豆瓣 ID、热度和添加时间戳必须为非负整数')
  }
  for (const group of [...f.playList, ...f.downloadList]) {
    for (const item of group) {
      try {
        const u = new URL(item.link)
        if (!['http:', 'https:'].includes(u.protocol)) throw new Error()
      } catch { return toast.error(`「${item.episode || '未命名集'}」地址必须是完整的 HTTP(S) URL`) }
    }
  }
  saving.value = true
  try {
    const resp: any = await ApiPost('/manage/film/update', { ...f, dbId: f.dbId || '0', hits: f.hits || '0', addTime: f.addTime || '0' })
    if (toast.result(resp)) await loadFilm()
  } catch {
    // 网络层统一展示错误；发生冲突时保留表单，由用户决定是否重新加载。
  } finally { saving.value = false }
}
const submitFilm = () => isEdit.value ? saveEdit() : addFilm()
const canLeave = async () => {
  if (saving.value || uploading.value) return false
  if (!dirty.value) return true
  return await confirm({ title: '放弃修改', message: '有尚未保存的影片信息，确认离开？' })
}
onBeforeRouteLeave(canLeave)
onBeforeRouteUpdate(canLeave)
watch(targetMid, loadFilm, { immediate: true })
</script>

<style scoped>
.add-fields { border: 0; padding: 0; margin: 0; min-width: 0; }
.edit-notice { margin: 0 0 1.25rem; font-size: 13px; line-height: 1.6; color: var(--fg-muted); }
.add-form {
  padding: 1.5rem;
  --field-label-w: 76px;
}

.add-section + .add-section {
  margin-top: 1.75rem;
  padding-top: 1.5rem;
  border-top: 1px solid var(--line);
}

.add-section__title {
  margin-bottom: 1rem;
  font-family: var(--font-display);
  font-size: 16px;
  font-weight: 600;
}

.poster-row {
  display: flex;
  align-items: flex-start;
  gap: .75rem;
  width: 100%;
}

.poster-preview {
  flex: 0 0 auto;
  width: 54px;
  height: 72px;
}

.add-foot {
  display: flex;
  justify-content: flex-end;
  gap: .5rem;
  margin-top: 1.75rem;
}
</style>
