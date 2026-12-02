<template>
  <div class="page">
    <UiPageHead eyebrow="New Title" title="添加影片" desc="手动录入影片, 影片 ID 由后端按时间戳自动生成"/>

    <form class="panel add-form" @submit.prevent="addFilm">
      <section class="add-section">
        <h2 class="add-section__title">基本信息</h2>
        <div class="admin-form">
          <UiField label="影片分类">
            <UiSelect v-model="currentClass" :options="categories" label-key="label" value-key="id" filterable
                      :empty-value="0" placeholder="选择二级分类" @change="changeClass"/>
          </UiField>
          <UiField label="影片名称">
            <UiInput v-model="form.name" placeholder="必填" clearable/>
          </UiField>
          <UiField label="影片别名">
            <UiInput v-model="form.subTitle" placeholder="可留空" clearable/>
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
            <UiInput v-model="form.dbId" number placeholder="可留空" clearable/>
          </UiField>
          <UiField label="豆瓣评分">
            <UiInput v-model="form.dbScore" placeholder="例: 8.6" clearable/>
          </UiField>
          <UiField label="影片热度">
            <UiInput v-model="form.hits" number placeholder="播放数, 默认 0" clearable/>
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
          <UiField label="播放来源" class="is-full">
            <UiInput v-model="playFrom" placeholder="播放源名称, 例: xxm3u8" clearable/>
          </UiField>
          <UiField label="剧情简介" class="is-full">
            <UiInput v-model="form.content" type="textarea" :rows="3" placeholder="影片剧情描述"/>
          </UiField>
          <UiField label="播放地址" class="is-full" hint="每集格式 名称$地址, 多集以 # 分隔">
            <UiInput v-model="form.playLink" type="textarea" :rows="4"
                     placeholder="第01集$https://xxx/index.m3u8#第02集$https://xxx/index.m3u8"/>
          </UiField>
        </div>
      </section>

      <div class="add-foot">
        <UiButton @click="resetForm">清空信息</UiButton>
        <UiButton variant="primary" native-type="submit" :loading="saving">添加影片</UiButton>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ApiGet, ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { uploadImage } from '@/utils/upload'
import { Preview } from '@/utils/preview'
import { UiButton, UiField, UiInput, UiPageHead, UiSelect, UiUpload } from '@/components/ui'

// 字段名与后端 FilmDetailVo 的 json tag 保持一致
const blankForm = () => ({
  cid: 0,
  pid: 0,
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
  dbId: '' as number | string,
  dbScore: '',
  hits: '' as number | string,
  playLink: '',
})

const form = ref(blankForm())
const playFrom = ref('')
const currentClass = ref(0)
const categories = ref<any[]>([])
const saving = ref(false)
const uploading = ref(false)

const changeClass = (id: any) => {
  const c = categories.value.find((item) => item.id == id)
  form.value.cid = c?.id ?? 0
  form.value.pid = c?.pid ?? 0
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
  if (!f.cid) return toast.error('请选择影片分类')
  if (!f.name.trim()) return toast.error('影片名称不能为空')
  if (!f.playLink.trim()) return toast.error('播放地址不能为空')
  saving.value = true
  ApiPost('/manage/film/add', {
    ...f,
    dbId: toInt(f.dbId),
    hits: toInt(f.hits),
    playFrom: playFrom.value.trim() ? [playFrom.value.trim()] : [],
  }).then((resp: any) => {
    if (toast.result(resp)) {
      form.value = blankForm()
      playFrom.value = ''
      currentClass.value = 0
    }
  }).finally(() => (saving.value = false))
}

const resetForm = async () => {
  if (!(await confirm({ title: '清空信息', message: '确认清空已填写的影片信息?' }))) return
  form.value = blankForm()
  playFrom.value = ''
  currentClass.value = 0
}

onMounted(() => {
  // 只有二级分类可以挂影片, 选项标签带上所属一级分类便于区分
  ApiGet('/manage/film/class/tree').then((resp: any) => {
    if (resp.code !== 0) return toast.error(resp.msg)
    const list: any[] = []
    ;(resp.data?.children || []).forEach((p: any) => {
      ;(p.children || []).forEach((c: any) => list.push({ ...c, label: `${p.name} / ${c.name}` }))
    })
    categories.value = list
  })
})
</script>

<style scoped>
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
