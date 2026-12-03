<template>
  <div class="manage-home" @keydown.esc="mobileOpen = false">
    <button v-if="mobile && mobileOpen" class="side-backdrop" type="button" aria-label="关闭导航" @click="mobileOpen = false"/>
    <aside id="admin-navigation" class="side" :class="{ 'is-collapsed': collapsed && !mobile, 'is-open': mobileOpen }" :inert="mobile && !mobileOpen">
      <RouterLink class="side__brand" to="/admin/index" @click="mobileOpen = false">
        <span class="side__tile"><UiIcon name="film" :size="19"/></span>
        <span v-show="!collapsed || mobile" class="side__name">{{ site.siteName || 'GoFilm' }}<small>管理控制台</small></span>
      </RouterLink>
      <nav class="side__nav" aria-label="后台导航" @click="mobileOpen = false">
        <div v-for="g in groups" :key="g.title" class="side__group">
          <p v-show="!collapsed || mobile" class="side__group-title">{{ g.title }}</p>
          <RouterLink v-for="item in g.items" :key="item.path" class="side__link" :to="item.path" :title="item.label">
            <UiIcon class="side__icon" :name="item.icon" :size="18"/>
            <span v-show="!collapsed || mobile" class="side__label">{{ item.label }}</span>
          </RouterLink>
        </div>
      </nav>
      <RouterLink class="side__back" to="/" title="返回前台"><UiIcon name="external" :size="16"/><span v-show="!collapsed || mobile">返回前台</span></RouterLink>
    </aside>

    <div class="manage-main">
      <header class="manage-head">
        <button class="icon-btn" type="button" :aria-label="navigationExpanded ? '收起菜单' : '展开菜单'" aria-controls="admin-navigation" :aria-expanded="navigationExpanded" @click="toggleNavigation">
          <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true"><path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" d="M4 7h16M4 12h16M4 17h16"/></svg>
        </button>
        <div class="manage-head__location"><span class="manage-head__title">管理后台</span><span class="manage-head__separator">/</span><span class="manage-head__section">{{ currentSection }}</span></div>
        <div class="manage-head__actions">
          <span v-if="user.nickName || user.userName" class="manage-head__user"><span class="manage-head__avatar" aria-hidden="true">{{ String(user.nickName || user.userName).slice(0, 1).toUpperCase() }}</span>{{ user.nickName || user.userName }}</span>
          <button class="manage-head__button" type="button" @click="pwd.open = true">修改密码</button>
          <button class="manage-head__button" type="button" @click="logout">退出登录</button>
        </div>
      </header>
      <main class="manage-view"><RouterView/></main>
    </div>

    <UiDialog v-model="pwd.open" title="修改密码" width="440px" @close="resetPwd">
      <form id="pwd-form" @submit.prevent="changePassword">
        <UiField label="当前密码"><UiInput v-model="pwd.password" type="password" autocomplete="current-password" placeholder="当前登录密码"/></UiField>
        <UiField label="新密码" hint="8-12 位, 需同时包含数字、大小写字母和特殊字符 !@#~$%^&*()+|_"><UiInput v-model="pwd.newPassword" type="password" autocomplete="new-password" placeholder="新密码"/></UiField>
        <UiField label="确认新密码"><UiInput v-model="pwd.confirm" type="password" autocomplete="new-password" placeholder="再次输入新密码"/></UiField>
      </form>
      <template #footer><UiButton @click="pwd.open = false">取消</UiButton><UiButton variant="primary" native-type="submit" form="pwd-form" :loading="pwd.loading">确认修改</UiButton></template>
    </UiDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import '@/styles/admin.css'
import { ApiGet, ApiPost } from '@/utils/request'
import { clearAuthToken } from '@/utils/token'
import { toast } from '@/utils/toast'
import { UiButton, UiDialog, UiField, UiIcon, UiInput } from '@/components/ui'

const router = useRouter()
const route = useRoute()
const collapsed = ref(false)
const mobile = ref(false)
const mobileOpen = ref(false)
const navigationExpanded = computed(() => mobile.value ? mobileOpen.value : !collapsed.value)
const toggleNavigation = () => {
  if (mobile.value) mobileOpen.value = !mobileOpen.value
  else collapsed.value = !collapsed.value
}
const viewport = window.matchMedia('(max-width: 760px)')
const syncViewport = () => { mobile.value = viewport.matches; mobileOpen.value = false }
syncViewport()
viewport.addEventListener('change', syncViewport)
onBeforeUnmount(() => viewport.removeEventListener('change', syncViewport))
const site = ref<Record<string, any>>({})
const user = ref<Record<string, any>>({})
const groups = [
  { title: '工作台', items: [{ label: '后台首页', path: '/admin/index', icon: 'layers' }] },
  { title: '内容管理', items: [
    { label: '影视信息', path: '/admin/film', icon: 'film' },
    { label: '影视分类', path: '/admin/film/class', icon: 'folder' },
    { label: '影片添加', path: '/admin/film/add', icon: 'plus' },
    { label: '专题合集', path: '/admin/system/topic', icon: 'layers' },
    { label: '海报管理', path: '/admin/system/banners', icon: 'image' }
  ] },
  { title: '采集与任务', items: [
    { label: '影视采集', path: '/admin/collect/index', icon: 'download' },
    { label: '失效记录', path: '/admin/collect/record', icon: 'warning' },
    { label: '任务管理', path: '/admin/cron/index', icon: 'clock' }
  ] },
  { title: '用户与互动', items: [
    { label: '用户管理', path: '/admin/user', icon: 'lock' },
    { label: '评论管理', path: '/admin/comments', icon: 'send' }
  ] },
  { title: '系统', items: [
    { label: '站点配置', path: '/admin/system/webSite', icon: 'settings' },
    { label: '文件上传', path: '/admin/file/upload', icon: 'upload' },
    { label: '开发计划', path: '/admin/plan', icon: 'map' }
  ] },
  { title: '工具', items: [
    { label: '批量热度', path: '/admin/tool/hits', icon: 'tool' }
  ] }
]
const currentSection = computed(() => groups.find(group => group.items.some(item => item.path === route.path))?.title || '工作台')
const logout = () => {
  ApiGet('/logout').catch(() => undefined).finally(() => {
    clearAuthToken()
    toast.success('已退出登录')
    router.replace('/admin/login')
  })
}

// 保留现有密码校验与服务端接口。
const pwd = reactive({ open: false, loading: false, password: '', newPassword: '', confirm: '' })
const resetPwd = () => Object.assign(pwd, { loading: false, password: '', newPassword: '', confirm: '' })
const changePassword = () => {
  if (!pwd.password || !pwd.newPassword) return toast.error('密码不能为空')
  if (pwd.newPassword !== pwd.confirm) return toast.error('两次输入的新密码不一致')
  if (pwd.newPassword === pwd.password) return toast.error('新密码不能与当前密码相同')
  pwd.loading = true
  ApiPost('/changePassword', { password: pwd.password, newPassword: pwd.newPassword })
      .then((resp: any) => { if (toast.result(resp)) pwd.open = false })
      .finally(() => (pwd.loading = false))
}
onMounted(() => {
  ApiGet('/manage/config/basic').then((resp: any) => { if (resp?.code === 0) site.value = resp.data })
  ApiGet('/manage/user/info').then((resp: any) => { if (resp?.code === 0) user.value = resp.data || {} })
})
</script>

<style scoped>
.manage-home { display: flex; min-height: 100vh; background: var(--bg); }
.side {
  display: flex; flex-direction: column; flex: 0 0 224px; width: 224px;
  padding: 22px 14px 14px; background: var(--bg-elevated); border-right: 1px solid var(--line);
  position: sticky; top: 0; height: 100vh; overflow-y: auto;
  transition: width .2s var(--ease), flex-basis .2s var(--ease);
}
.side.is-collapsed { flex-basis: 72px; width: 72px; padding-inline: 12px; }
.side__brand { display: flex; align-items: center; gap: 10px; padding: 0 8px 24px; color: var(--fg); }
.side__tile { display: grid; place-items: center; flex: 0 0 34px; height: 34px; border-radius: 10px; color: var(--accent-ink); background: var(--accent); }
.side__name { font-size: 18px; font-weight: 650; line-height: 1.3; max-width: 150px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.side__name small { display: block; margin-top: 4px; font-size: 11px; font-weight: 400; color: var(--fg-subtle); letter-spacing: .08em; }
.side__nav { display: flex; flex-direction: column; gap: 18px; flex: 1; }
.side__group-title { padding: 0 12px 6px; font-size: 11px; font-weight: 500; color: var(--fg-subtle); letter-spacing: .05em; }
.side__link { position: relative; display: flex; align-items: center; gap: 11px; padding: 9px 12px; margin-block: 2px; min-height: 40px; font-size: 14px; color: var(--fg-muted); border-radius: var(--r-sm); white-space: nowrap; transition: background-color .16s var(--ease), color .16s var(--ease); }
.side__link:hover { color: var(--fg); background: var(--surface); }
.side__link.router-link-exact-active { color: var(--accent-strong); background: rgb(var(--glow-rgb) / .13); font-weight: 600; }
.side__link.router-link-exact-active::before { content: ''; position: absolute; left: 0; width: 3px; height: 18px; border-radius: 3px; background: var(--accent); }
.side__icon { flex-shrink: 0; }
.side.is-collapsed .side__brand, .side.is-collapsed .side__link, .side.is-collapsed .side__back { justify-content: center; padding-inline: 0; }
.side.is-collapsed .side__nav { gap: 12px; }
.side__back { display: flex; align-items: center; gap: 10px; padding: 12px; margin-top: 18px; font-size: 13px; color: var(--fg-subtle); border-radius: var(--r-sm); }
.side__back:hover { background: var(--surface); color: var(--accent); }
.manage-main { display: flex; flex-direction: column; flex: 1; min-width: 0; }
.manage-head { display: flex; align-items: center; gap: 12px; height: 64px; flex-shrink: 0; padding: 0 28px; background: var(--bg-elevated); border-bottom: 1px solid var(--line); }
.manage-head .icon-btn { width: 34px; height: 34px; border-radius: var(--r-sm); }
.manage-head__location { display: flex; align-items: center; gap: 12px; font-size: 13px; white-space: nowrap; }
.manage-head__title, .manage-head__separator { color: var(--fg-subtle); }
.manage-head__section { color: var(--fg); font-weight: 500; }
.manage-head__actions { display: flex; align-items: center; gap: 12px; margin-left: auto; }
.manage-head__user { display: flex; align-items: center; gap: 8px; max-width: 180px; overflow: hidden; white-space: nowrap; font-size: 13px; }
.manage-head__avatar { display: grid; place-items: center; width: 28px; height: 28px; flex-shrink: 0; border-radius: 50%; background: var(--surface); color: var(--accent-strong); font-size: 12px; font-weight: 600; }
.manage-head__button { padding: 8px; border-radius: var(--r-xs); color: var(--fg-subtle); font-size: 12px; white-space: nowrap; }
.manage-head__button:hover { background: var(--surface); color: var(--fg); }
.manage-view { flex: 1; padding: 28px; min-width: 0; }
.side-backdrop { display: none; }
@media (max-width: 1100px) { .manage-head { padding-inline: 20px; } .manage-view { padding: 20px; } }
@media (max-width: 760px) {
  .side { position: fixed; z-index: 31; top: 64px; left: 0; width: 244px; height: calc(100dvh - 64px); transform: translateX(-100%); visibility: hidden; transition: transform .2s var(--ease), visibility .2s; }
  .side.is-open { transform: translateX(0); visibility: visible; }
  .side-backdrop { display: block; position: fixed; z-index: 30; inset: 64px 0 0; background: rgb(28 24 20 / .35); }
  .manage-head { position: sticky; top: 0; z-index: 32; padding-inline: 16px; gap: 8px; }
  .manage-head__location { gap: 8px; }
  .manage-head__title, .manage-head__separator, .manage-head__user { display: none; }
  .manage-head__actions { gap: 0; }
  .manage-head__button { min-height: 40px; }
  .manage-view { padding: 20px 16px; }
}
@media (prefers-reduced-motion: reduce) { .side, .side__link { transition: none; } }
</style>
