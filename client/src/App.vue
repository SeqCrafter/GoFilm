<template>
  <div class="app-shell" :class="{ 'is-manage': isManage }">
    <!-- 管理后台与登录页有自己的布局, 不显示前台头尾 -->
    <AppHeader v-if="showChrome"/>
    <main class="app-main" :class="{ 'has-header': showChrome && !isHome }">
      <RouterView v-slot="{ Component }">
        <Transition name="fade" mode="out-in">
          <component :is="Component"/>
        </Transition>
      </RouterView>
    </main>
    <AppFooter v-if="showChrome"/>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, provide, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import AppHeader from './components/layout/AppHeader.vue'
import AppFooter from './components/layout/AppFooter.vue'

const THEME_KEY = 'gofilm.theme'

const route = useRoute()
const isManage = computed(() => route.path.startsWith('/admin') || route.path.startsWith('/manage'))
const isHome = computed(() => route.path === '/' || route.path === '/index')
const showChrome = computed(() => !isManage.value && !route.meta?.bare)

const isDark = ref(false)
const isMobile = ref(false)

const applyTheme = (dark: boolean) => {
  isDark.value = dark
  document.documentElement.setAttribute('data-mode', dark ? 'dark' : 'light')
}

const toggleTheme = () => {
  applyTheme(!isDark.value)
  localStorage.setItem(THEME_KEY, isDark.value ? 'dark' : 'light')
}

const syncDevice = () => {
  isMobile.value = window.innerWidth < 768
}

onMounted(() => {
  const saved = localStorage.getItem(THEME_KEY)
  applyTheme(saved ? saved === 'dark' : window.matchMedia('(prefers-color-scheme: dark)').matches)
  syncDevice()
  window.addEventListener('resize', syncDevice)
})

provide('global', reactive({ isDark, isMobile, toggleTheme }))
</script>

<style scoped>
.app-shell {
  display: flex;
  flex-direction: column;
  min-height: 100vh;
  background: var(--bg);
  color: var(--fg);
}

.app-shell:not(.is-manage) {
  --header-h: 76px;
  /* 区块之间拉开, 区块内标题到内容收紧, 让"新的一块从这里开始"一眼可读 */
  --space-section: clamp(2.75rem, 5vw, 4.25rem);
}
@media (max-width: 640px) {
  .app-shell:not(.is-manage) { --header-h: 66px; }
}

@media (prefers-reduced-motion: reduce) {
  .app-shell:not(.is-manage) :deep(*),
  .app-shell:not(.is-manage) :deep(*::before),
  .app-shell:not(.is-manage) :deep(*::after) {
    animation-duration: .01ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: .01ms !important;
    scroll-behavior: auto !important;
  }
}

.app-main {
  flex: 1 0 auto;
  width: 100%;
}

/* 顶栏为 fixed, 非首页为内容让出顶栏高度; 首页 Hero 铺到顶栏下方 */
.app-main.has-header {
  padding-top: 88px;
}

@media (max-width: 640px) {
  .app-main.has-header {
    padding-top: 72px;
  }
}
</style>
