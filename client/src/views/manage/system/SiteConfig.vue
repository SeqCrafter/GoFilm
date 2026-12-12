<template>
  <div class="page">
    <UiPageHead eyebrow="Site" title="站点配置" desc="网站名称、SEO 信息、首页公告与维护开关"/>

    <form class="panel cfg" @submit.prevent="updateBasicConfig">
      <UiField label="网站名称">
        <UiInput v-model="site.siteName" placeholder="显示在导航栏、页脚与浏览器标题"/>
      </UiField>
      <UiField label="网站域名" hint="完整地址, 例: https://film.example.com 或 http://127.0.0.1:3600">
        <UiInput v-model="site.domain"/>
      </UiField>
      <UiField label="网站 Logo">
        <div class="logo-row">
          <img v-if="site.logo" class="admin-thumb logo-preview" :src="site.logo" alt="" @click="Preview([site.logo])"/>
          <div class="admin-inline">
            <UiInput v-model="site.logo" placeholder="Logo 图片 URL" clearable/>
            <UiUpload :loading="uploading" @file="onUpload"/>
          </div>
        </div>
      </UiField>
      <UiField label="搜索关键字" hint="SEO keywords, 多个以逗号分隔">
        <UiInput v-model="site.keyword"/>
      </UiField>
      <UiField label="网站描述">
        <UiInput v-model="site.describe" type="textarea" :rows="2"/>
      </UiField>
      <UiField label="播放器地址" hint="仅用于非 jlplayer 线路。可填域名、以 ?url= 结尾的地址或含 {url} 的模板。留空使用 https://jimaoys99.com/parse?url=">
        <UiInput v-model="site.playerUrl" placeholder="例: https://example.com/parse?url={url}&autoplay=1" clearable/>
      </UiField>
      <UiField label="人机校验站点密钥" hint="Cloudflare Turnstile 的 Site Key, 填写后前台注册页显示人机验证; 与下方私有密钥同时留空即关闭">
        <UiInput v-model="site.turnstileSiteKey" placeholder="例: 0x4AAAAAAA..." clearable/>
      </UiField>
      <UiField label="人机校验私有密钥" hint="Cloudflare Turnstile 的 Secret Key, 只保存在服务端, 不会下发到前台">
        <UiInput v-model="site.turnstileSecretKey" type="password" placeholder="例: 0x4AAAAAAA..." clearable/>
      </UiField>
      <UiField label="首页公告" hint="首页 Hero 下方的滚动公告, 留空时显示默认欢迎语">
        <UiInput v-model="site.notice" type="textarea" :rows="2" placeholder="多段内容可用 · 分隔"/>
      </UiField>
      <UiField label="网站状态">
        <UiSwitch v-model="site.state" active-text="开启" inactive-text="关闭"/>
      </UiField>
      <UiField label="维护提示" hint="网站关闭时向访客展示的文字">
        <UiInput v-model="site.hint" :disabled="site.state"/>
      </UiField>

      <div class="cfg__foot">
        <UiButton variant="danger" @click="resetToDefault">恢复默认配置</UiButton>
        <span class="grow"/>
        <UiButton @click="getBasicInfo">撤销修改</UiButton>
        <UiButton variant="primary" native-type="submit" :loading="saving">保存</UiButton>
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
import { refreshSiteConfig } from '@/utils/siteConfig'
import { UiButton, UiField, UiInput, UiPageHead, UiSwitch, UiUpload } from '@/components/ui'

const blank = () => ({ siteName: '', domain: '', logo: '', keyword: '', describe: '', notice: '', state: true, hint: '', playerUrl: '', turnstileSiteKey: '', turnstileSecretKey: '' })
const site = ref(blank())
const saving = ref(false)
const uploading = ref(false)

const getBasicInfo = () => {
  ApiGet('/manage/config/basic').then((resp: any) => {
    if (resp.code === 0) site.value = { ...blank(), ...resp.data }
    else toast.error(resp.msg)
  })
}

const updateBasicConfig = () => {
  if (!site.value.siteName.trim()) return toast.error('网站名称不能为空')
  saving.value = true
  ApiPost('/manage/config/basic/update', site.value).then((resp: any) => {
    if (toast.result(resp)) {
      // 前台缓存的站点配置立即失效, 播放页下次打开使用新地址
      refreshSiteConfig()
      getBasicInfo()
    }
  }).finally(() => (saving.value = false))
}

const resetToDefault = async () => {
  if (!(await confirm({ title: '恢复默认配置', message: '站点配置将恢复为初始值, 当前修改会丢失, 是否继续?', danger: true, confirmText: '恢复' }))) return
  ApiGet('/manage/config/basic/reset').then((resp: any) => {
    if (toast.result(resp)) getBasicInfo()
  })
}

const onUpload = async (file: File) => {
  uploading.value = true
  const url = await uploadImage(file)
  uploading.value = false
  if (url) site.value.logo = url
}

onMounted(getBasicInfo)
</script>

<style scoped>
.cfg {
  max-width: 860px;
  padding: 1.5rem;
  --field-label-w: 96px;
}

.logo-row {
  display: flex;
  align-items: center;
  gap: .75rem;
  width: 100%;
}

.logo-preview {
  flex: 0 0 auto;
  width: 36px;
  height: 36px;
  border-radius: 9px;
}

.cfg__foot {
  display: flex;
  flex-wrap: wrap;
  gap: .5rem;
  margin-top: 1.5rem;
  padding-top: 1.25rem;
  border-top: 1px solid var(--line);
}

.grow {
  flex: 1 1 auto;
}
</style>
