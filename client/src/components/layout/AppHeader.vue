<template>
  <header class="topbar" :class="{ 'is-floating': floating }" :data-mode="navbarMode">
    <div class="shell topbar__shell">
      <div class="topbar__inner">
        <button class="icon-btn burger" type="button" aria-label="打开菜单" @click="drawer = true">
          <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
            <path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" d="M4 7h16M4 12h16M4 17h16"/>
          </svg>
        </button>

        <RouterLink class="brand" to="/">
          <span class="brand__tile">
            <svg viewBox="0 0 24 24" width="17" height="17" aria-hidden="true">
              <path fill="currentColor"
                    d="M4 5.5A1.5 1.5 0 015.5 4h9A1.5 1.5 0 0116 5.5v13a1.5 1.5 0 01-1.5 1.5h-9A1.5 1.5 0 014 18.5zm13 3.2 3.3 2.3a.8.8 0 001.2-.7V6.7a.8.8 0 00-1.2-.7L17 8.3z"/>
            </svg>
          </span>
          <span class="brand__name line-1">{{ site.siteName || 'GoFilm' }}</span>
        </RouterLink>

        <nav class="nav" aria-label="主导航">
          <RouterLink class="nav__link" :class="{ 'is-active': isHome }" to="/">首页</RouterLink>
          <div
              v-for="n in navs"
              :key="n.id"
              class="nav__item"
              @mouseenter="openMenu(n.id)"
              @mouseleave="closeMenu"
              @focusin="openMenu(n.id)"
              @focusout="closeMenu"
          >
            <RouterLink class="nav__link" :class="{ 'is-active': activePid === String(n.id) }"
                        :to="`/vod/type/${n.id}`" @click="activeMenu = null">
              {{ n.name }}
              <svg class="nav__chevron" :class="{ 'is-open': activeMenu === n.id }" viewBox="0 0 24 24"
                   width="12" height="12" aria-hidden="true">
                <path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"
                      stroke-linejoin="round" d="M6 9l6 6 6-6"/>
              </svg>
            </RouterLink>
            <Transition name="drop">
              <div v-if="activeMenu === n.id && childrenOf(n).length" class="dropdown"
                   :class="{ 'dropdown--wide': childrenOf(n).length > 6 }">
                <RouterLink
                    v-for="c in childrenOf(n)"
                    :key="c.id"
                    class="dropdown__item"
                    :to="{ path: `/vod/type/${n.id}`, query: { Category: String(c.id) } }"
                    @click="activeMenu = null"
                >{{ c.name }}</RouterLink>
              </div>
            </Transition>
          </div>
          <RouterLink class="nav__link" active-class="is-active" to="/rank">排行</RouterLink>
          <RouterLink class="nav__link" active-class="is-active" to="/topic">专题</RouterLink>
        </nav>

        <div class="topbar__right">
          <button class="search" type="button" aria-label="搜索影片" @click="searchOpen = true">
            <svg class="search__icon" viewBox="0 0 24 24" width="15" height="15" aria-hidden="true">
              <path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"
                    d="M11 4a7 7 0 100 14 7 7 0 000-14zM17 17l3.5 3.5"/>
            </svg>
            <span class="search__placeholder">搜索影片、演员</span>
            <kbd class="search__kbd">⌘K</kbd>
          </button>

          <button class="icon-btn" type="button" :aria-label="isDark ? '切换到浅色' : '切换到深色'"
                  @click="toggleTheme">
            <svg v-if="isDark" viewBox="0 0 24 24" width="17" height="17" aria-hidden="true">
              <path fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"
                    d="M12 3v2m0 14v2M3 12h2m14 0h2M5.6 5.6l1.4 1.4m10 10 1.4 1.4m0-12.8-1.4 1.4m-10 10L5.6 18.4"/>
              <circle cx="12" cy="12" r="4" fill="none" stroke="currentColor" stroke-width="1.7"/>
            </svg>
            <svg v-else viewBox="0 0 24 24" width="17" height="17" aria-hidden="true">
              <path fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round"
                    d="M20 14.5A8 8 0 019.5 4a8 8 0 1010.5 10.5z"/>
            </svg>
          </button>

          <!-- 已登录: 用户菜单 -->
          <div v-if="user" class="user" @mouseenter="userMenu = true" @mouseleave="userMenu = false">
            <button class="user__btn" type="button" :aria-expanded="userMenu" @click="userMenu = !userMenu">
              <span class="user__avatar">{{ initial }}</span>
              <span class="user__name line-1">{{ user.nickName || user.userName }}</span>
            </button>
            <Transition name="drop">
              <div v-if="userMenu" class="dropdown dropdown--right user__menu">
                <p class="user__head">
                  <b class="line-1">{{ user.nickName || user.userName }}</b>
                  <span>{{ user.role === 'admin' ? '管理员' : '普通会员' }}</span>
                </p>
                <RouterLink v-if="user.role === 'admin'" class="dropdown__item" to="/admin/index"
                            @click="userMenu = false">管理后台</RouterLink>
                <RouterLink class="dropdown__item" to="/me" @click="userMenu = false">账号设置</RouterLink>
                <RouterLink class="dropdown__item" to="/me/history" @click="userMenu = false">观看记录</RouterLink>
                <RouterLink class="dropdown__item" to="/me/favorites" @click="userMenu = false">我的收藏</RouterLink>
                <button class="dropdown__item" type="button" @click="logout">退出登录</button>
              </div>
            </Transition>
          </div>

          <!-- 未登录: 前台登录 / 注册 -->
          <RouterLink v-else class="btn btn-primary btn-sm login"
                      :to="{ path: '/login', query: { redirect: route.fullPath } }">
            <svg viewBox="0 0 24 24" width="15" height="15" aria-hidden="true">
              <path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"
                    stroke-linejoin="round" d="M14 4h4a2 2 0 012 2v12a2 2 0 01-2 2h-4M10 8l-4 4 4 4M6 12h10"/>
            </svg>
            登录
          </RouterLink>
        </div>
      </div>
    </div>

    <SearchDialog v-model="searchOpen"/>

    <Transition name="fade">
      <div v-if="drawer" class="drawer-mask" @click="drawer = false">
        <nav class="drawer" @click.stop>
          <div class="drawer__head">
            <span class="brand__name">{{ site.siteName || 'GoFilm' }}</span>
            <button class="icon-btn" type="button" aria-label="关闭菜单" @click="drawer = false">✕</button>
          </div>
          <RouterLink class="drawer__link" to="/" @click="drawer = false">首页</RouterLink>
          <RouterLink
              v-for="n in navs"
              :key="n.id"
              class="drawer__link"
              :to="`/vod/type/${n.id}`"
              @click="drawer = false"
          >{{ n.name }}</RouterLink>
          <RouterLink class="drawer__link" to="/rank" @click="drawer = false">排行</RouterLink>
          <RouterLink class="drawer__link" to="/topic" @click="drawer = false">专题</RouterLink>
          <RouterLink v-if="!user" class="drawer__link" :to="{ path: '/login', query: { redirect: route.fullPath } }"
                      @click="drawer = false">登录 / 注册</RouterLink>
          <template v-else>
            <RouterLink class="drawer__link" to="/me" @click="drawer = false">账号设置</RouterLink>
            <RouterLink class="drawer__link" to="/me/history" @click="drawer = false">观看记录</RouterLink>
            <RouterLink class="drawer__link" to="/me/favorites" @click="drawer = false">我的收藏</RouterLink>
            <button class="drawer__link" type="button" @click="logout">退出登录</button>
          </template>
        </nav>
      </div>
    </Transition>
  </header>
</template>

<script setup lang="ts">
import { computed, inject, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ApiGet } from '@/utils/request'
import { authState, clearAuthToken, getToken, setToken, setUser } from '@/utils/token'
import { toast } from '@/utils/toast'
import SearchDialog from './SearchDialog.vue'

const route = useRoute()
const router = useRouter()
const globalState = inject<any>('global')

const site = ref<Record<string, any>>({})
const navs = ref<any[]>([])
const drawer = ref(false)
const searchOpen = ref(false)
const userMenu = ref(false)
const activeMenu = ref<number | null>(null)
const scrolled = ref(false)

const isHome = computed(() => route.path === '/' || route.path === '/index')
const activePid = computed(() => (route.path.startsWith('/vod/type/') ? String(route.params.pid ?? '') : ''))
const isDark = computed(() => globalState?.isDark ?? false)
// 全站页首融入背景，滚动后才显示玻璃底板。
const floating = computed(() => scrolled.value)
// 播放区始终为深色；日间模式的页首导航也使用浅色文字，滚动后恢复全局主题。
const navbarMode = computed(() => route.path === '/vod/play' && !floating.value ? 'dark' : undefined)
const user = computed(() => (getToken() ? authState.user : null))
const initial = computed(() => (user.value?.nickName || user.value?.userName || '?').slice(0, 1).toUpperCase())

const childrenOf = (n: any) => (Array.isArray(n?.children) ? n.children.filter((c: any) => c?.show) : [])

let closeTimer: ReturnType<typeof setTimeout> | null = null
const openMenu = (id: number) => {
  if (closeTimer) clearTimeout(closeTimer)
  activeMenu.value = id
}
// 稍作延迟, 鼠标从按钮移到下拉面板的间隙不会关闭
const closeMenu = () => {
  closeTimer = setTimeout(() => (activeMenu.value = null), 120)
}

const toggleTheme = () => globalState?.toggleTheme?.()

const logout = () => {
  userMenu.value = false
  drawer.value = false
  ApiGet('/logout').catch(() => undefined).finally(() => {
    clearAuthToken()
    toast.success('已退出登录')
  })
}

const onScroll = () => {
  scrolled.value = window.scrollY > 8
}

// ⌘K / Ctrl+K 打开搜索
const onKey = (e: KeyboardEvent) => {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    searchOpen.value = !searchOpen.value
  }
}

onMounted(() => {
  onScroll()
  window.addEventListener('scroll', onScroll, { passive: true })
  window.addEventListener('keydown', onKey)
  ApiGet('/config/basic').then((resp: any) => {
    if (resp?.code === 0) site.value = resp.data
  })
  ApiGet('/navCategory').then((resp: any) => {
    if (resp?.code === 0 && Array.isArray(resp.data)) navs.value = resp.data
  })
  // 有 token 时刷新一次用户信息(角色可能已变更)
  // 静默请求, token 失效时只清理本地登录态, 不弹提示也不跳转
  const token = getToken()
  if (token?.value) {
    fetch('/api/user/info', { headers: { [token.key]: token.value } })
        .then((r) => {
          if (r.status === 401) {
            clearAuthToken()
            return null
          }
          const t = r.headers.get('new-token')
          if (t) setToken(t)
          return r.json()
        })
        .then((resp: any) => {
          if (resp?.code === 0 && resp.data) setUser(resp.data)
        })
        .catch(() => undefined)
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('scroll', onScroll)
  window.removeEventListener('keydown', onKey)
  if (closeTimer) clearTimeout(closeTimer)
})
</script>

<style scoped>
/* 页首无底板、描边和模糊，滚动后才凸显磨玻璃导航。 */
.topbar {
  position: fixed;
  inset: 0 0 auto 0;
  z-index: 60;
  pointer-events: none;
}

.topbar__shell {
  padding-top: 12px;
  pointer-events: auto;
  transition: padding .45s var(--ease);
}

.topbar.is-floating .topbar__shell {
  padding-top: 12px;
}

.topbar__inner {
  display: flex;
  align-items: center;
  gap: .75rem;
  height: 64px;
  padding: 0 .75rem 0 .5rem;
  border-radius: var(--r-full);
  background: transparent;
  backdrop-filter: none;
  -webkit-backdrop-filter: none;
  box-shadow: none;
  transition: background-color .25s var(--ease), box-shadow .25s var(--ease);
}

.topbar.is-floating .topbar__inner {
  background: color-mix(in srgb, var(--bg) 92%, transparent);
  backdrop-filter: saturate(160%) blur(20px);
  -webkit-backdrop-filter: saturate(160%) blur(20px);
  box-shadow: inset 0 0 0 1px var(--line), 0 10px 30px -18px rgb(var(--shadow-color) / .6);
}

[data-mode="dark"] .topbar.is-floating .topbar__inner {
  background: rgb(9 8 7 / .78);
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: .6rem;
  flex: 0 1 auto;
  min-width: 0;
  padding-left: .25rem;
  margin-right: .5rem;
  color: var(--fg);
}

.brand__tile {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 36px;
  width: 36px;
  height: 36px;
  border-radius: var(--r-full);
  color: var(--accent-ink);
  background: linear-gradient(145deg, var(--glow), var(--accent));
  box-shadow: var(--shadow-glow);
}

.brand__name {
  font-family: var(--font-display);
  font-size: 19px;
  font-weight: 600;
  letter-spacing: .01em;
  white-space: nowrap;
}

.nav {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: .1rem;
  flex: 1 1 auto;
  min-width: 0;
}

.nav__item {
  position: relative;
}

.nav__link {
  display: inline-flex;
  align-items: center;
  gap: .25rem;
  height: 40px;
  padding: 0 .8rem;
  font-size: 14px;
  color: var(--fg-muted);
  border-radius: var(--r-full);
  white-space: nowrap;
  transition: color .2s var(--ease), background-color .2s var(--ease);
}

.nav__link:hover {
  color: var(--fg);
  background: rgb(28 24 20 / .06);
}

[data-mode="dark"] .nav__link:hover {
  background: rgb(242 234 222 / .08);
}

.nav__link.is-active {
  color: var(--accent-strong);
  background: var(--surface);
  font-weight: 600;
}

[data-mode="dark"] .nav__link.is-active {
  background: rgb(242 234 222 / .1);
}

.nav__chevron {
  opacity: .6;
  transition: transform .2s var(--ease);
}

.nav__chevron.is-open {
  transform: rotate(180deg);
}

/* 子分类下拉: 按钮下方的玻璃面板, 两列 */
.dropdown {
  position: absolute;
  top: calc(100% + 10px);
  left: 0;
  z-index: 2;
  display: grid;
  grid-template-columns: 1fr;
  gap: .1rem;
  min-width: 150px;
  padding: .45rem;
  border-radius: var(--r-lg);
  background: rgb(250 247 241 / .88);
  backdrop-filter: saturate(150%) blur(16px);
  -webkit-backdrop-filter: saturate(150%) blur(16px);
  box-shadow: inset 0 0 0 1px var(--line), 0 18px 40px -24px rgb(var(--shadow-color) / .55);
}

[data-mode="dark"] .dropdown {
  background: rgb(18 16 13 / .9);
}

/* 鼠标从按钮移到面板时的桥接区域 */
.dropdown::before {
  content: "";
  position: absolute;
  inset: -12px 0 auto 0;
  height: 12px;
}

.dropdown--wide {
  grid-template-columns: repeat(2, minmax(0, 1fr));
  min-width: 190px;
}

.dropdown--right {
  left: auto;
  right: 0;
}

.dropdown__item {
  display: block;
  width: 100%;
  padding: .55rem .85rem;
  font-size: 13px;
  text-align: left;
  color: var(--fg-muted);
  border-radius: var(--r-sm);
  white-space: nowrap;
  transition: color .18s var(--ease), background-color .18s var(--ease);
}

.dropdown__item:hover {
  color: var(--fg);
  background: rgb(28 24 20 / .06);
}

[data-mode="dark"] .dropdown__item:hover {
  background: rgb(242 234 222 / .08);
}

.topbar__right {
  display: flex;
  align-items: center;
  gap: .4rem;
  flex: 0 0 auto;
  margin-left: auto;
}

.search {
  display: flex;
  align-items: center;
  gap: .55rem;
  width: 210px;
  height: 36px;
  margin-right: .35rem;
  padding: 0 .4rem 0 .8rem;
  border-radius: var(--r-full);
  color: var(--fg-subtle);
  background: rgb(28 24 20 / .05);
  box-shadow: inset 0 0 0 1px var(--line);
  transition: background-color .2s var(--ease), box-shadow .2s var(--ease);
}

[data-mode="dark"] .search {
  background: rgb(242 234 222 / .06);
}

.search:hover {
  box-shadow: inset 0 0 0 1px var(--line-strong);
}

.search__icon {
  flex: 0 0 auto;
}

.search__placeholder {
  flex: 1 1 auto;
  font-size: 13px;
  text-align: left;
  white-space: nowrap;
  overflow: hidden;
}

.search__kbd {
  flex: 0 0 auto;
  padding: 2px 6px;
  font-size: 11px;
  font-family: inherit;
  color: var(--fg-subtle);
  border-radius: var(--r-full);
  background: rgb(28 24 20 / .08);
}

[data-mode="dark"] .search__kbd {
  background: rgb(242 234 222 / .1);
}

.login {
  flex: 0 0 auto;
  margin-left: .25rem;
}

/* 用户菜单 */
.user {
  position: relative;
  margin-left: .25rem;
}

.user__btn {
  display: inline-flex;
  align-items: center;
  gap: .5rem;
  height: 38px;
  max-width: 160px;
  padding: 0 .8rem 0 .25rem;
  border-radius: var(--r-full);
  font-size: 13px;
  color: var(--fg);
  background: rgb(28 24 20 / .05);
}

[data-mode="dark"] .user__btn {
  background: rgb(242 234 222 / .06);
}

.user__avatar {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 auto;
  width: 30px;
  height: 30px;
  border-radius: var(--r-full);
  font-size: 13px;
  font-weight: 600;
  color: var(--accent-ink);
  background: linear-gradient(145deg, var(--glow), var(--accent));
}

.user__menu {
  min-width: 170px;
}

.user__head {
  display: flex;
  flex-direction: column;
  gap: .1rem;
  padding: .45rem .85rem .6rem;
  margin-bottom: .2rem;
  border-bottom: 1px solid var(--line);
  font-size: 13px;
}

.user__head span {
  font-size: 11.5px;
  color: var(--fg-faint);
}

.burger {
  display: none;
}

.drop-enter-active,
.drop-leave-active {
  transition: opacity .18s var(--ease), transform .18s var(--ease);
}

.drop-enter-from,
.drop-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}

/* 抽屉 */
.drawer-mask {
  position: fixed;
  inset: 0;
  z-index: 90;
  background: rgb(0 0 0 / .4);
  backdrop-filter: blur(3px);
  pointer-events: auto;
}

.drawer {
  position: absolute;
  top: 0;
  left: 0;
  display: flex;
  flex-direction: column;
  gap: .2rem;
  width: min(78vw, 320px);
  height: 100%;
  padding: 1rem;
  background: var(--bg);
  box-shadow: var(--shadow-lg);
}

.drawer__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: .25rem .35rem 1rem;
  border-bottom: 1px solid var(--line);
  margin-bottom: .5rem;
}

.drawer__link {
  padding: .8rem .6rem;
  font-size: 15px;
  text-align: left;
  color: var(--fg-muted);
  border-radius: var(--r-sm);
}

.drawer__link:hover {
  color: var(--accent);
  background: var(--surface-2);
}

@media (max-width: 1180px) {
  .search {
    width: 40px;
    padding: 0;
    justify-content: center;
  }

  .search__placeholder,
  .search__kbd {
    display: none;
  }

  .user__name {
    display: none;
  }

  .user__btn {
    padding-right: .25rem;
  }
}

@media (max-width: 1023px) {
  .nav {
    display: none;
  }

  .burger {
    display: inline-flex;
  }
}

@media (max-width: 640px) {
  .topbar__shell {
    padding-top: 10px;
  }

  .topbar.is-floating .topbar__shell {
    padding-top: 8px;
  }

  .topbar__inner {
    height: 56px;
    padding-inline: .25rem;
    gap: .25rem;
  }

  .brand {
    gap: .35rem;
    margin-right: 0;
    padding-left: 0;
  }

  .brand__name {
    font-size: 16px;
  }

  .topbar__right {
    gap: .2rem;
  }

  .search {
    margin-right: 0;
  }

  .login {
    padding: 0 .8rem;
  }
}
@media (max-width: 360px) {
  .login svg { display: none; }
  .login { margin-left: 0; }
  .brand__tile { flex-basis: 30px; width: 30px; height: 30px; }
}
</style>
