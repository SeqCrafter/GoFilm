<template>
  <div class="manage-home">
    <aside class="side" :class="{ 'is-collapsed': collapsed }">
      <RouterLink class="side__brand" to="/admin/index">
        <span class="side__tile">
          <svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true">
            <path fill="currentColor"
                  d="M4 5.5A1.5 1.5 0 015.5 4h9A1.5 1.5 0 0116 5.5v13a1.5 1.5 0 01-1.5 1.5h-9A1.5 1.5 0 014 18.5zm13 3.2 3.3 2.3a.8.8 0 001.2-.7V6.7a.8.8 0 00-1.2-.7L17 8.3z"/>
          </svg>
        </span>
        <span v-show="!collapsed" class="side__name">{{ site.siteName || 'GoFilm' }}</span>
      </RouterLink>

      <nav class="side__nav">
        <div v-for="g in groups" :key="g.title" class="side__group">
          <p v-show="!collapsed" class="side__group-title">{{ g.title }}</p>
          <RouterLink
              v-for="item in g.items"
              :key="item.path"
              class="side__link"
              :to="item.path"
              :title="item.label"
          >
            <UiIcon class="side__icon" :name="item.icon" :size="18"/>
            <span v-show="!collapsed" class="side__label">{{ item.label }}</span>
          </RouterLink>
        </div>
      </nav>

      <RouterLink v-show="!collapsed" class="side__back" to="/">← 返回前台</RouterLink>
    </aside>

    <div class="manage-main">
      <header class="manage-head">
        <button class="icon-btn" type="button" :aria-label="collapsed ? '展开菜单' : '收起菜单'"
                @click="collapsed = !collapsed">
          <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
            <path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" d="M4 7h16M4 12h16M4 17h16"/>
          </svg>
        </button>

        <span class="manage-head__title">后台管理中心</span>

        <div class="manage-head__actions">
          <span v-if="user.nickName || user.userName" class="manage-head__user">{{ user.nickName || user.userName }}</span>
          <button class="chip" type="button" @click="pwd.open = true">修改密码</button>
          <button class="chip" type="button" @click="logout">退出登录</button>
        </div>
      </header>

      <main class="manage-view">
        <RouterView/>
      </main>
    </div>

    <!-- 修改密码 -->
    <UiDialog v-model="pwd.open" title="修改密码" width="440px" @close="resetPwd">
      <form id="pwd-form" @submit.prevent="changePassword">
        <UiField label="当前密码">
          <UiInput v-model="pwd.password" type="password" autocomplete="current-password" placeholder="当前登录密码"/>
        </UiField>
        <UiField label="新密码" hint="8-12 位, 需同时包含数字、大小写字母和特殊字符 !@#~$%^&*()+|_">
          <UiInput v-model="pwd.newPassword" type="password" autocomplete="new-password" placeholder="新密码"/>
        </UiField>
        <UiField label="确认新密码">
          <UiInput v-model="pwd.confirm" type="password" autocomplete="new-password" placeholder="再次输入新密码"/>
        </UiField>
      </form>
      <template #footer>
        <UiButton @click="pwd.open = false">取消</UiButton>
        <UiButton variant="primary" native-type="submit" form="pwd-form" :loading="pwd.loading">确认修改</UiButton>
      </template>
    </UiDialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import '@/styles/admin.css'
import { ApiGet, ApiPost } from '@/utils/request'
import { clearAuthToken } from '@/utils/token'
import { toast } from '@/utils/toast'
import { UiButton, UiDialog, UiField, UiIcon, UiInput } from '@/components/ui'

const router = useRouter()
const collapsed = ref(false)
const site = ref<Record<string, any>>({})
const user = ref<Record<string, any>>({})

const groups = [
  {
    title: '网站管理',
    items: [
      { label: '站点配置', path: '/admin/system/webSite', icon: 'settings' },
      { label: '海报管理', path: '/admin/system/banners', icon: 'image' },
      { label: '专题合集', path: '/admin/system/topic', icon: 'layers' }
    ]
  },
  {
    title: '采集管理',
    items: [
      { label: '影视采集', path: '/admin/collect/index', icon: 'download' },
      { label: '失效记录', path: '/admin/collect/record', icon: 'warning' }
    ]
  },
  {
    title: '定时任务',
    items: [{ label: '任务管理', path: '/admin/cron/index', icon: 'clock' }]
  },
  {
    title: '影片管理',
    items: [
      { label: '影视分类', path: '/admin/film/class', icon: 'folder' },
      { label: '影视信息', path: '/admin/film', icon: 'film' },
      { label: '影片添加', path: '/admin/film/add', icon: 'plus' }
    ]
  },
  {
    title: '文件管理',
    items: [{ label: '文件上传', path: '/admin/file/upload', icon: 'upload' }]
  },
  {
    title: '开发文档',
    items: [{ label: '开发计划', path: '/admin/plan', icon: 'map' }]
  }
]

const logout = () => {
  ApiGet('/logout').catch(() => undefined).finally(() => {
    clearAuthToken()
    toast.success('已退出登录')
    router.replace('/admin/login')
  })
}

// 修改密码: 调用已有的 /changePassword 接口
const pwd = reactive({ open: false, loading: false, password: '', newPassword: '', confirm: '' })
const resetPwd = () => Object.assign(pwd, { loading: false, password: '', newPassword: '', confirm: '' })
const changePassword = () => {
  if (!pwd.password || !pwd.newPassword) return toast.error('密码不能为空')
  if (pwd.newPassword !== pwd.confirm) return toast.error('两次输入的新密码不一致')
  if (pwd.newPassword === pwd.password) return toast.error('新密码不能与当前密码相同')
  pwd.loading = true
  ApiPost('/changePassword', { password: pwd.password, newPassword: pwd.newPassword })
      .then((resp: any) => {
        if (toast.result(resp)) pwd.open = false
      })
      .finally(() => (pwd.loading = false))
}

onMounted(() => {
  ApiGet('/manage/config/basic').then((resp: any) => {
    if (resp?.code === 0) site.value = resp.data
  })
  ApiGet('/manage/user/info').then((resp: any) => {
    if (resp?.code === 0) user.value = resp.data || {}
  })
})
</script>

<style scoped>
.manage-home {
  display: flex;
  min-height: 100vh;
  background: var(--bg);
}

/* 侧栏 */
.side {
  display: flex;
  flex-direction: column;
  flex: 0 0 216px;
  width: 216px;
  padding: 1.1rem .8rem;
  border-right: 1px solid var(--line);
  background: var(--bg-elevated);
  transition: width .24s var(--ease), flex-basis .24s var(--ease);
  position: sticky;
  top: 0;
  height: 100vh;
  overflow-y: auto;
}

.side.is-collapsed {
  flex-basis: 68px;
  width: 68px;
}

.side__brand {
  display: flex;
  align-items: center;
  gap: .6rem;
  padding: .35rem .45rem 1.1rem;
  color: var(--fg);
}

.side__tile {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 auto;
  width: 30px;
  height: 30px;
  border-radius: 9px;
  color: var(--accent-ink);
  background: linear-gradient(145deg, var(--glow), var(--accent));
}

.side__name {
  font-family: var(--font-display);
  font-size: 17px;
  font-weight: 600;
  white-space: nowrap;
}

.side__nav {
  display: flex;
  flex-direction: column;
  gap: .9rem;
  flex: 1 1 auto;
}

.side__group-title {
  padding: .2rem .55rem;
  font-size: 10.5px;
  font-weight: 600;
  letter-spacing: .2em;
  text-transform: uppercase;
  color: var(--accent);
}

.side__link {
  display: flex;
  align-items: center;
  gap: .55rem;
  padding: .5rem .55rem;
  font-size: 14px;
  color: var(--fg-muted);
  border-radius: var(--r-sm);
  transition: all .18s var(--ease);
  white-space: nowrap;
}

.side__link:hover {
  color: var(--fg);
  background: var(--surface-2);
}

.side__link.router-link-exact-active {
  color: var(--accent);
  background: rgb(var(--glow-rgb) / .12);
}

.side__icon {
  opacity: .75;
}

.side__link:hover .side__icon,
.side__link.router-link-exact-active .side__icon {
  opacity: 1;
}

/* 折叠时只显示图标, 图标居中; 分组之间用细线分隔代替分组标题 */
.side.is-collapsed .side__brand,
.side.is-collapsed .side__link {
  justify-content: center;
}

.side.is-collapsed .side__nav {
  gap: .5rem;
}

.side.is-collapsed .side__group + .side__group {
  padding-top: .5rem;
  border-top: 1px solid var(--line);
}

.side__back {
  padding: .6rem .55rem;
  font-size: 13px;
  color: var(--fg-faint);
}

/* 右侧 */
.manage-main {
  display: flex;
  flex-direction: column;
  flex: 1 1 auto;
  min-width: 0;
}

.manage-head {
  display: flex;
  align-items: center;
  gap: .9rem;
  height: 64px;
  padding: 0 1.5rem;
  border-bottom: 1px solid var(--line);
  background: var(--bg-elevated);
}

.manage-head__title {
  white-space: nowrap;
  font-family: var(--font-display);
  font-size: 17px;
  font-weight: 600;
}

.manage-head__actions {
  display: flex;
  align-items: center;
  gap: .75rem;
  margin-left: auto;
}

.manage-head__user {
  font-size: 13px;
  color: var(--fg-subtle);
}

.manage-view {
  flex: 1 1 auto;
  padding: 1.5rem;
  min-width: 0;
}

@media (max-width: 900px) {
  .side {
    flex-basis: 68px;
    width: 68px;
  }

  .side__name,
  .side__group-title,
  .side__back {
    display: none;
  }

  .side__label {
    display: none;
  }

  .side__brand,
  .side__link {
    justify-content: center;
  }

  .side__nav {
    gap: .5rem;
  }

  .side__group + .side__group {
    padding-top: .5rem;
    border-top: 1px solid var(--line);
  }

  .manage-view {
    padding: 1rem;
  }
}

@media (max-width: 560px) {
  .manage-head {
    padding: 0 .75rem;
    gap: .5rem;
  }

  .manage-head__title,
  .manage-head__user {
    display: none;
  }
}
</style>
