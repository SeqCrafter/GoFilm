<template>
  <div class="shell center">
    <!-- 顶部身份卡: 头像、昵称与收藏/观看统计 -->
    <header class="center__head">
      <div class="center__identity">
        <span class="center__avatar" aria-hidden="true">{{ initial }}</span>
        <div class="center__intro">
          <span class="center__greet">{{ greeting }}</span>
          <h1 class="display-md center__name line-1">{{ displayName }}</h1>
          <p class="center__meta">{{ roleLabel }} · UID {{ user?.id ?? '—' }}</p>
        </div>
      </div>
      <dl class="center__stats">
        <div class="center__stat">
          <dt>我的收藏</dt>
          <dd>{{ stats.favorites }}<span>部</span></dd>
        </div>
        <div class="center__stat">
          <dt>观看记录</dt>
          <dd>{{ stats.history }}<span>部</span></dd>
        </div>
      </dl>
    </header>

    <div class="center__body">
      <nav class="center__nav" aria-label="个人中心">
        <RouterLink
            v-for="item in navs"
            :key="item.to"
            class="center__nav-link"
            :to="item.to"
            exact-active-class="is-active"
        >
          <UiIcon :name="item.icon" :size="15"/>
          <span>{{ item.label }}</span>
        </RouterLink>
      </nav>

      <div class="center__main">
        <RouterView/>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ApiGet } from '@/utils/request'
import { authState, setUser } from '@/utils/token'
import UiIcon from '@/components/ui/UiIcon.vue'

const route = useRoute()

const navs = [
  { label: '个人资料', to: '/me', icon: 'settings' },
  { label: '账号安全', to: '/me/security', icon: 'lock' },
  { label: '我的收藏', to: '/me/favorites', icon: 'film' },
  { label: '观看记录', to: '/me/history', icon: 'clock' },
]

const stats = reactive({ favorites: 0, history: 0 })

const user = computed(() => authState.user)
const displayName = computed(() => user.value?.nickName || user.value?.userName || '未登录')
const initial = computed(() => displayName.value.slice(0, 1).toUpperCase())
const roleLabel = computed(() => (user.value?.role === 'admin' ? '管理员' : '普通会员'))
const greeting = computed(() => {
  const hour = new Date().getHours()
  if (hour < 6) return '夜深了'
  if (hour < 11) return '早上好'
  if (hour < 14) return '中午好'
  if (hour < 18) return '下午好'
  return '晚上好'
})

// 收藏与观看记录的总数用于顶部统计, 只取分页信息, 不拉取列表
const loadStats = () => {
  ApiGet('/user/favorites', { current: 1, pageSize: 1 }).then((resp: any) => {
    if (resp?.code === 0) stats.favorites = Number(resp.data?.paging?.total ?? 0)
  }).catch(() => undefined)
  ApiGet('/user/history', { current: 1, pageSize: 1 }).then((resp: any) => {
    if (resp?.code === 0) stats.history = Number(resp.data?.paging?.total ?? 0)
  }).catch(() => undefined)
}

onMounted(() => {
  loadStats()
  // 用接口返回的最新资料校正本地缓存的登录信息, 昵称等改动切换页面后仍然生效
  ApiGet('/user/info').then((resp: any) => {
    if (resp?.code === 0 && resp.data) setUser(resp.data)
  }).catch(() => undefined)
})

watch(() => route.path, loadStats)
</script>

<style scoped>
.center {
  padding-top: 1.25rem;
}

/* 身份卡 */
.center__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 1.25rem 2rem;
  padding: 1.4rem clamp(1.1rem, 2vw, 1.75rem);
  border: 1px solid var(--line);
  border-radius: var(--r-xl);
  background:
    radial-gradient(120% 160% at 0% 0%, color-mix(in srgb, var(--glow) 16%, transparent), transparent 58%),
    var(--bg-elevated);
}

.center__identity {
  display: flex;
  align-items: center;
  gap: 1rem;
  min-width: 0;
}

.center__avatar {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 60px;
  width: 60px;
  height: 60px;
  border-radius: var(--r-full);
  font-family: var(--font-display);
  font-size: 26px;
  font-weight: 600;
  color: var(--accent-ink);
  background: linear-gradient(145deg, var(--glow), var(--accent));
  box-shadow: var(--shadow-glow);
}

.center__intro {
  min-width: 0;
}

.center__greet {
  font-size: 12px;
  letter-spacing: .14em;
  color: var(--fg-subtle);
}

.center__name {
  margin-top: .2rem;
  font-size: clamp(1.25rem, 2vw, 1.6rem);
}

.center__meta {
  margin-top: .2rem;
  font-size: 12.5px;
  color: var(--fg-subtle);
}

.center__stats {
  display: flex;
  align-items: center;
  margin: 0;
}

.center__stat {
  padding: 0 1.35rem;
  border-left: 1px solid var(--line);
}

.center__stat:first-child {
  border-left: none;
}

.center__stat dt {
  font-size: 12px;
  color: var(--fg-subtle);
}

.center__stat dd {
  display: flex;
  align-items: baseline;
  gap: .2rem;
  margin: .15rem 0 0;
  font-family: var(--font-display);
  font-size: 22px;
  font-weight: 600;
  line-height: 1.2;
  color: var(--fg);
}

.center__stat dd span {
  font-family: var(--font-sans);
  font-size: 12px;
  font-weight: 400;
  color: var(--fg-subtle);
}

/* 左侧导航 + 右侧内容 */
.center__body {
  display: grid;
  grid-template-columns: 208px minmax(0, 1fr);
  gap: 1.75rem;
  align-items: start;
  margin-top: 1.5rem;
}

.center__nav {
  position: sticky;
  top: calc(var(--header-h) + .5rem);
  display: flex;
  flex-direction: column;
  gap: .15rem;
  padding: .45rem;
  border: 1px solid var(--line);
  border-radius: var(--r-lg);
  background: var(--bg-elevated);
}

.center__nav-link {
  display: flex;
  align-items: center;
  gap: .6rem;
  min-height: 40px;
  padding: 0 .75rem;
  font-size: 13.5px;
  color: var(--fg-muted);
  border-radius: var(--r-sm);
  transition: color .18s var(--ease), background-color .18s var(--ease);
}

.center__nav-link:hover {
  color: var(--fg);
  background: var(--surface);
}

.center__nav-link.is-active {
  color: var(--accent-strong);
  font-weight: 600;
  background: color-mix(in srgb, var(--glow) 16%, var(--surface));
}

.center__main {
  min-width: 0;
}

@media (max-width: 900px) {
  .center__body {
    grid-template-columns: minmax(0, 1fr);
    gap: 1.1rem;
  }

  .center__nav {
    position: static;
    flex-direction: row;
    gap: .25rem;
    padding: .35rem;
    overflow-x: auto;
    scrollbar-width: none;
  }

  .center__nav::-webkit-scrollbar {
    display: none;
  }

  .center__nav-link {
    flex: 0 0 auto;
    padding-inline: .8rem;
    white-space: nowrap;
  }
}

/* 窄屏上四项平铺会溢出, 改为两列网格一次显示完整 */
@media (max-width: 560px) {
  .center__nav {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    overflow: visible;
  }

  .center__nav-link {
    justify-content: center;
    padding-inline: .5rem;
  }
}

@media (max-width: 640px) {
  .center__stat {
    padding: 0 1rem;
  }

  .center__stat dd {
    font-size: 19px;
  }
}
</style>
