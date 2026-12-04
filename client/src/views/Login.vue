<template>
  <div class="auth">
    <!-- 左侧: 海报墙 -->
    <aside class="auth__art" aria-hidden="true">
      <div class="auth__wall">
        <div v-for="(col, ci) in columns" :key="ci" class="auth__col" :class="`auth__col--${ci}`">
          <img v-for="(src, i) in col" :key="i" :src="src" alt="" loading="lazy" @error="hideImg"/>
        </div>
      </div>
      <div class="auth__art-fade"/>
      <div class="auth__art-copy">
        <span class="eyebrow">Now Showing</span>
        <p class="auth__slogan">今晚，<br/>想看点什么？</p>
        <p class="auth__desc">{{ siteName }}—— 影片、剧集、综艺、动漫与短剧在线观看</p>
      </div>
    </aside>

    <!-- 右侧: 表单 -->
    <main class="auth__panel">
      <div class="auth__top">
        <RouterLink class="auth__brand" to="/">
          <span class="auth__tile">
            <svg viewBox="0 0 24 24" width="17" height="17" aria-hidden="true">
              <path fill="currentColor"
                    d="M4 5.5A1.5 1.5 0 015.5 4h9A1.5 1.5 0 0116 5.5v13a1.5 1.5 0 01-1.5 1.5h-9A1.5 1.5 0 014 18.5zm13 3.2 3.3 2.3a.8.8 0 001.2-.7V6.7a.8.8 0 00-1.2-.7L17 8.3z"/>
            </svg>
          </span>
          <span class="auth__brand-name">{{ siteName }}</span>
        </RouterLink>
        <button class="auth__back" type="button" @click="back">
          <svg viewBox="0 0 24 24" width="14" height="14" aria-hidden="true">
            <path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"
                  d="M19 12H5M11 6l-6 6 6 6"/>
          </svg>
          返回
        </button>
      </div>

      <div class="auth__box">
        <span class="eyebrow">{{ isRegister ? 'Create Account' : 'Welcome Back' }}</span>
        <h1 class="display-md auth__title">{{ isRegister ? '创建账号' : '欢迎回来' }}</h1>
        <p class="auth__hint">{{ isRegister ? '注册后即可同步观看记录与收藏' : '登录后同步观看记录、收藏与会员权益' }}</p>

        <div class="auth__tabs" role="tablist">
          <button type="button" role="tab" :aria-selected="!isRegister" :class="{ 'is-active': !isRegister }"
                  @click="switchMode('login')">登录</button>
          <button type="button" role="tab" :aria-selected="isRegister" :class="{ 'is-active': isRegister }"
                  @click="switchMode('register')">注册</button>
        </div>

        <form class="auth__form" @submit.prevent="submit">
          <label class="field">
            <span class="field__label">{{ isRegister ? '用户名' : '账号' }}</span>
            <input v-model.trim="form.userName" class="field__input" type="text" autocomplete="username"
                   :placeholder="isRegister ? '3-20 位中文、字母、数字或下划线' : '用户名 / 邮箱'"/>
          </label>

          <label v-if="isRegister" class="field">
            <span class="field__label">邮箱 <em>(选填)</em></span>
            <input v-model.trim="form.email" class="field__input" type="email" autocomplete="email"
                   placeholder="用于找回账号"/>
          </label>

          <label class="field">
            <span class="field__label">密码</span>
            <span class="field__wrap">
              <input v-model="form.password" class="field__input" :type="showPwd ? 'text' : 'password'"
                     :autocomplete="isRegister ? 'new-password' : 'current-password'"
                     :placeholder="isRegister ? '6-32 位密码' : '输入密码'"/>
              <button class="field__eye" type="button" tabindex="-1" :aria-label="showPwd ? '隐藏密码' : '显示密码'"
                      @click="showPwd = !showPwd">
                <svg viewBox="0 0 24 24" width="17" height="17" aria-hidden="true">
                  <path fill="none" stroke="currentColor" stroke-width="1.6"
                        d="M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z"/>
                  <circle cx="12" cy="12" r="3" fill="none" stroke="currentColor" stroke-width="1.6"/>
                  <path v-if="showPwd" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" d="M4 4l16 16"/>
                </svg>
              </button>
            </span>
          </label>

          <label v-if="isRegister" class="field">
            <span class="field__label">确认密码</span>
            <input v-model="form.confirm" class="field__input" :type="showPwd ? 'text' : 'password'"
                   autocomplete="new-password" placeholder="再次输入密码"/>
          </label>

          <div v-if="isRegister && turnstileSiteKey" ref="turnstileHost" class="auth__captcha"/>

          <button class="btn btn-primary auth__submit" type="submit" :disabled="loading">
            {{ loading ? '请稍候…' : (isRegister ? '注册' : '登录') }}
            <span class="auth__submit-orb">
              <svg viewBox="0 0 24 24" width="13" height="13" aria-hidden="true">
                <path fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"
                      d="M5 12h14M13 6l6 6-6 6"/>
              </svg>
            </span>
          </button>
        </form>

        <p class="auth__switch">
          <template v-if="isRegister">已有账号？<button type="button" @click="switchMode('login')">直接登录</button></template>
          <template v-else>还没有账号？<button type="button" @click="switchMode('register')">立即注册</button></template>
        </p>
      </div>

      <p class="auth__legal">登录即表示同意本站的服务条款与隐私政策</p>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { toast } from '@/utils/toast'
import { ApiGet, ApiPost } from '@/utils/request'
import { getToken, setUser } from '@/utils/token'
import { getGlobalTheme } from '@/utils/theme'
import { loadTurnstile, type TurnstileApi } from '@/utils/turnstile'

const router = useRouter()
const route = useRoute()

const isRegister = computed(() => route.path === '/register')
const loading = ref(false)
const showPwd = ref(false)
const form = reactive({ userName: '', email: '', password: '', confirm: '' })
const siteName = ref('GoFilm')
const posters = ref<string[]>([])
// Cloudflare Turnstile: 站点密钥由后台下发, 私有密钥只在服务端
const turnstileSiteKey = ref('')
const turnstileHost = ref<HTMLElement | null>(null)
const turnstileToken = ref('')
let turnstileApi: TurnstileApi | null = null
let turnstileWidget = ''

// 海报墙分 3 列, 每列首尾相接用于无缝滚动
const columns = computed(() => {
  const list = posters.value
  if (!list.length) return [[], [], []] as string[][]
  const cols: string[][] = [[], [], []]
  list.forEach((src, i) => cols[i % 3].push(src))
  return cols.map((c) => [...c, ...c])
})

const hideImg = (e: Event) => ((e.target as HTMLImageElement).style.visibility = 'hidden')

const redirectTarget = () => {
  const r = String(route.query.redirect || '/')
  // 只允许站内相对地址, 且前台登录不跳进后台
  return r.startsWith('/') && !r.startsWith('//') && !r.startsWith('/admin') ? r : '/'
}

const switchMode = (mode: 'login' | 'register') => {
  router.replace({ path: mode === 'login' ? '/login' : '/register', query: route.query })
}

// 只有注册页且后台配置了站点密钥时才挂载人机校验组件
const mountCaptcha = async () => {
  const host = turnstileHost.value
  if (!host || !turnstileSiteKey.value) return
  if (!turnstileApi) {
    try {
      turnstileApi = await loadTurnstile()
    } catch {
      toast.error('人机验证加载失败, 请检查网络后刷新页面')
      return
    }
  }
  // 等待脚本期间可能已经切回登录页
  if (!host.isConnected) return
  turnstileToken.value = ''
  turnstileWidget = turnstileApi.render(host, {
    sitekey: turnstileSiteKey.value,
    theme: getGlobalTheme(),
    callback: (token: string) => { turnstileToken.value = token },
    'expired-callback': () => { turnstileToken.value = '' },
    'error-callback': () => { turnstileToken.value = '' },
  })
}

const clearCaptcha = () => {
  if (turnstileApi && turnstileWidget) {
    try { turnstileApi.remove(turnstileWidget) } catch { /* 组件已卸载 */ }
  }
  turnstileWidget = ''
  turnstileToken.value = ''
}

// Turnstile 令牌只能使用一次, 提交失败后需要重新验证
const resetCaptcha = () => {
  turnstileToken.value = ''
  if (turnstileApi && turnstileWidget) {
    try { turnstileApi.reset(turnstileWidget) } catch { /* 组件已卸载 */ }
  }
}

watch([isRegister, turnstileSiteKey], async () => {
  clearCaptcha()
  if (!isRegister.value || !turnstileSiteKey.value) return
  await nextTick()
  void mountCaptcha()
}, { immediate: true })

onBeforeUnmount(clearCaptcha)

const back = () => {
  if (window.history.length > 1) router.back()
  else router.push('/')
}

const submit = () => {
  if (!form.userName || !form.password) return toast.error('账号和密码不能为空')
  if (isRegister.value && form.password !== form.confirm) return toast.error('两次输入的密码不一致')
  if (isRegister.value && turnstileSiteKey.value && !turnstileToken.value) return toast.error('请先完成人机验证')

  loading.value = true
  const req = isRegister.value
      ? ApiPost('/user/register', { userName: form.userName, email: form.email, password: form.password, turnstileToken: turnstileToken.value })
      : ApiPost('/user/login', { userName: form.userName, password: form.password })
  req.then((resp: any) => {
    if (resp?.code !== 0) {
      toast.error(resp?.msg || (isRegister.value ? '注册失败' : '登录失败'))
      if (isRegister.value) resetCaptcha()
      return
    }
    // token 已由请求拦截器从响应头写入 localStorage
    if (!getToken()) return toast.error('未获取到登录凭证, 请重试')
    setUser(resp.data)
    toast.success(isRegister.value ? '注册成功, 已自动登录' : '登录成功')
    router.replace(redirectTarget())
  }).catch(() => { if (isRegister.value) resetCaptcha() }).finally(() => (loading.value = false))
}

onMounted(() => {
  ApiGet('/config/basic').then((resp: any) => {
    if (resp?.code !== 0) return
    if (resp.data?.siteName) siteName.value = resp.data.siteName
    // 站点密钥可公开, 后台未配置时为空, 注册页就不加载人机校验
    turnstileSiteKey.value = String(resp.data?.turnstileSiteKey || '')
  })
  ApiGet('/index').then((resp: any) => {
    if (resp?.code !== 0) return
    const d = resp.data || {}
    const pics = [...(d.trending || []), ...(d.newArrivals || [])]
        .map((m: any) => m?.picture)
        .filter(Boolean)
    posters.value = Array.from(new Set(pics)).slice(0, 18) as string[]
  })
})
</script>

<style scoped>
.auth {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  min-height: 100vh;
  background: var(--bg);
}

/* 海报墙 */
.auth__art {
  position: relative;
  overflow: hidden;
  background: var(--surface);
}

.auth__wall {
  position: absolute;
  inset: -10% -14% -10% -6%;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 1.25rem;
  transform: rotate(-8deg);
}

.auth__col {
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
  animation: wall-up 60s linear infinite;
}

.auth__col--1 {
  animation-name: wall-down;
  animation-duration: 70s;
}

.auth__col--2 {
  animation-duration: 80s;
}

.auth__col img {
  width: 100%;
  aspect-ratio: 2 / 3;
  object-fit: cover;
  border-radius: var(--r-lg);
  box-shadow: 0 24px 50px -30px rgb(var(--shadow-color) / .8);
}

@keyframes wall-up {
  from { transform: translateY(0); }
  to { transform: translateY(-50%); }
}

@keyframes wall-down {
  from { transform: translateY(-50%); }
  to { transform: translateY(0); }
}

@media (prefers-reduced-motion: reduce) {
  .auth__col {
    animation: none;
  }
}

.auth__art-fade {
  position: absolute;
  inset: 0;
  background:
    linear-gradient(to right, transparent 55%, var(--bg) 100%),
    linear-gradient(to top, var(--bg) 0%, rgb(250 247 241 / .7) 30%, transparent 60%);
}

[data-mode="dark"] .auth__art-fade {
  background:
    linear-gradient(to right, transparent 55%, var(--bg) 100%),
    linear-gradient(to top, var(--bg) 0%, rgb(9 8 7 / .7) 30%, transparent 60%);
}

.auth__art-copy {
  position: absolute;
  left: clamp(1.5rem, 4vw, 3.5rem);
  bottom: clamp(2rem, 6vh, 4rem);
  right: 2rem;
}

.auth__slogan {
  margin-top: .9rem;
  font-family: var(--font-display);
  font-size: clamp(2rem, 3.6vw, 3rem);
  font-weight: 600;
  line-height: 1.2;
  color: var(--fg);
}

.auth__desc {
  margin-top: 1rem;
  font-size: 13.5px;
  color: var(--fg-muted);
}

/* 表单区域 */
.auth__panel {
  display: flex;
  flex-direction: column;
  padding: 1.5rem clamp(1.25rem, 6vw, 5.5rem);
}

.auth__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.auth__brand {
  display: inline-flex;
  align-items: center;
  gap: .6rem;
  color: var(--fg);
}

.auth__tile {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: var(--r-full);
  color: var(--accent-ink);
  background: linear-gradient(145deg, var(--glow), var(--accent));
  box-shadow: var(--shadow-glow);
}

.auth__brand-name {
  font-family: var(--font-display);
  font-size: 19px;
  font-weight: 600;
}

.auth__back {
  display: inline-flex;
  align-items: center;
  gap: .35rem;
  font-size: 13px;
  color: var(--fg-subtle);
}

.auth__back:hover {
  color: var(--accent);
}

.auth__box {
  width: min(400px, 100%);
  margin: auto;
  padding: 3rem 0;
}

.auth__title {
  margin-top: .9rem;
}

.auth__hint {
  margin-top: .5rem;
  font-size: 13px;
  color: var(--fg-subtle);
}

.auth__tabs {
  display: inline-flex;
  gap: .25rem;
  margin-top: 1.75rem;
  padding: 4px;
  border-radius: var(--r-full);
  background: var(--surface);
  box-shadow: inset 0 0 0 1px var(--line);
}

.auth__tabs button {
  height: 34px;
  padding: 0 1.1rem;
  font-size: 13px;
  color: var(--fg-muted);
  border-radius: var(--r-full);
  transition: all .2s var(--ease);
}

.auth__tabs button.is-active {
  color: var(--accent-ink);
  background: var(--accent);
  box-shadow: var(--shadow-glow);
}

.auth__form {
  display: flex;
  flex-direction: column;
  gap: 1.1rem;
  margin-top: 1.75rem;
}

.field {
  display: flex;
  flex-direction: column;
  gap: .45rem;
}

.field__label {
  font-size: 12.5px;
  color: var(--fg-muted);
}

.field__label em {
  font-style: normal;
  color: var(--fg-faint);
}

.field__wrap {
  position: relative;
  display: block;
}

.field__input {
  width: 100%;
  height: 44px;
  padding: 0 1rem;
  font-size: 14px;
  color: var(--fg);
  border-radius: var(--r-md);
  border: 1px solid var(--line-strong);
  background: var(--surface);
  outline: none;
  transition: border-color .2s var(--ease), box-shadow .2s var(--ease), background-color .2s var(--ease);
}

.field__wrap .field__input {
  padding-right: 2.75rem;
}

.field__input::placeholder {
  color: var(--fg-faint);
}

.field__input:focus {
  border-color: rgb(var(--glow-rgb) / .7);
  background: var(--bg-elevated);
  box-shadow: 0 0 0 3px rgb(var(--glow-rgb) / .18);
}

.field__eye {
  position: absolute;
  top: 50%;
  right: .6rem;
  display: inline-flex;
  padding: .3rem;
  color: var(--fg-faint);
  transform: translateY(-50%);
}

.field__eye:hover {
  color: var(--fg);
}

.auth__captcha {
  display: flex;
  justify-content: center;
  min-height: 65px;
}

.auth__submit {
  position: relative;
  width: 100%;
  height: 48px;
  margin-top: .5rem;
  font-size: 14.5px;
}

.auth__submit-orb {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border-radius: var(--r-full);
  background: rgb(255 255 255 / .2);
}

.auth__submit:disabled {
  opacity: .6;
  cursor: not-allowed;
}

.auth__switch {
  margin-top: 1.5rem;
  font-size: 13px;
  text-align: center;
  color: var(--fg-subtle);
}

.auth__switch button {
  color: var(--accent);
}

.auth__switch button:hover {
  text-decoration: underline;
}

.auth__legal {
  font-size: 11.5px;
  text-align: center;
  color: var(--fg-faint);
}

@media (max-width: 900px) {
  .auth {
    grid-template-columns: 1fr;
  }

  .auth__art {
    display: none;
  }
}
</style>
