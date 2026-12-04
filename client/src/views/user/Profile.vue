<template>
  <div class="pane">
    <section class="card">
      <header class="card__head">
        <h2 class="card__title">个人资料</h2>
        <p class="card__desc">昵称会显示在顶栏头像、评论与观看记录中。</p>
      </header>

      <div class="card__body">
        <div class="avatar">
          <span class="avatar__tile" aria-hidden="true">{{ initial }}</span>
          <div class="avatar__text">
            <b>头像</b>
            <p>暂未开放上传，当前显示昵称首字。</p>
          </div>
        </div>

        <form class="form" @submit.prevent="save">
          <label class="field">
            <span class="field__label">昵称</span>
            <input v-model.trim="form.nickName" class="field__input" type="text" maxlength="20"
                   placeholder="设置你的昵称"/>
            <span class="field__hint">最多 20 个字符，留空时使用用户名</span>
          </label>
          <label class="field">
            <span class="field__label">邮箱</span>
            <input v-model.trim="form.email" class="field__input" type="email" autocomplete="email"
                   placeholder="用于登录，可留空"/>
            <span class="field__hint">邮箱也可以用于登录，需要与其它账号不重复</span>
          </label>
          <button class="btn btn-primary btn-sm field__submit" type="submit" :disabled="saving">
            {{ saving ? '保存中…' : '保存资料' }}
          </button>
        </form>
      </div>
    </section>

    <section class="card">
      <header class="card__head">
        <h2 class="card__title">账号信息</h2>
        <p class="card__desc">用户名、编号与注册时间不可修改。</p>
      </header>
      <dl class="facts">
        <div>
          <dt>用户名</dt>
          <dd>{{ info.userName || '—' }}</dd>
        </div>
        <div>
          <dt>用户编号</dt>
          <dd>UID {{ info.id || '—' }}</dd>
        </div>
        <div>
          <dt>账号类型</dt>
          <dd>{{ info.role === 'admin' ? '管理员' : '普通会员' }}</dd>
        </div>
        <div>
          <dt>注册时间</dt>
          <dd>{{ joined }}</dd>
        </div>
      </dl>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ApiGet, ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { authState, setUser } from '@/utils/token'

const form = reactive({ nickName: '', email: '' })
const info = reactive<Record<string, any>>({})
const saving = ref(false)

const displayName = computed(() => String(form.nickName || info.nickName || info.userName || '?'))
const initial = computed(() => displayName.value.slice(0, 1).toUpperCase())
const joined = computed(() => {
  const raw = info.createdAt
  if (!raw) return '—'
  const date = new Date(raw)
  return Number.isNaN(date.getTime()) ? String(raw) : date.toLocaleDateString('zh-CN')
})

const apply = (data: any) => {
  if (!data) return
  Object.assign(info, data)
  form.nickName = data.nickName || ''
  form.email = data.email || ''
}

const save = () => {
  if (saving.value) return
  if ([...form.nickName].length > 20) {
    toast.error('昵称不能超过 20 个字符')
    return
  }
  saving.value = true
  ApiPost('/user/profile', { nickName: form.nickName, email: form.email }).then((resp: any) => {
    if (resp?.code !== 0) {
      toast.error(resp?.msg || '保存失败，请重试')
      return
    }
    apply(resp.data)
    setUser(resp.data)
    toast.success('资料已保存')
  }).catch(() => undefined).finally(() => (saving.value = false))
}

onMounted(() => {
  // 先用本地缓存的登录信息填充, 再用接口返回的最新资料校正
  apply(authState.user)
  ApiGet('/user/info').then((resp: any) => {
    if (resp?.code !== 0) return
    apply(resp.data)
    setUser(resp.data)
  }).catch(() => undefined)
})
</script>

<style scoped>
.pane {
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
}

.card {
  padding: 1.35rem clamp(1.1rem, 2vw, 1.6rem);
  border: 1px solid var(--line);
  border-radius: var(--r-lg);
  background: var(--bg-elevated);
}

.card__head {
  padding-bottom: .85rem;
  border-bottom: 1px solid var(--line);
}

.card__title {
  font-family: var(--font-display);
  font-size: 17px;
  font-weight: 600;
}

.card__desc {
  margin-top: .25rem;
  font-size: 12.5px;
  color: var(--fg-subtle);
}

.card__body {
  padding-top: 1.15rem;
}

.avatar {
  display: flex;
  align-items: center;
  gap: .9rem;
}

.avatar__tile {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 56px;
  width: 56px;
  height: 56px;
  border-radius: var(--r-full);
  font-family: var(--font-display);
  font-size: 23px;
  font-weight: 600;
  color: var(--accent-ink);
  background: linear-gradient(145deg, var(--glow), var(--accent));
  box-shadow: var(--shadow-glow);
}

.avatar__text b {
  font-size: 13.5px;
  font-weight: 600;
}

.avatar__text p {
  margin-top: .1rem;
  font-size: 12.5px;
  color: var(--fg-subtle);
}

.form {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  max-width: 460px;
  margin-top: 1.3rem;
}

.field {
  display: flex;
  flex-direction: column;
  gap: .4rem;
}

.field__label {
  font-size: 12.5px;
  color: var(--fg-muted);
}

.field__hint {
  font-size: 12px;
  color: var(--fg-faint);
}

.field__input {
  width: 100%;
  height: 42px;
  padding: 0 .9rem;
  font-size: 14px;
  color: var(--fg);
  border-radius: var(--r-md);
  border: 1px solid var(--line-strong);
  background: var(--surface);
  outline: none;
  transition: border-color .2s var(--ease), box-shadow .2s var(--ease), background-color .2s var(--ease);
}

.field__input::placeholder {
  color: var(--fg-faint);
}

.field__input:focus {
  border-color: rgb(var(--glow-rgb) / .7);
  background: var(--bg-elevated);
  box-shadow: 0 0 0 3px rgb(var(--glow-rgb) / .18);
}

.field__submit {
  align-self: flex-start;
  margin-top: .2rem;
}

.field__submit:disabled {
  opacity: .6;
  cursor: not-allowed;
}

.facts {
  margin: .75rem 0 0;
}

.facts > div {
  display: grid;
  grid-template-columns: 88px minmax(0, 1fr);
  gap: .75rem;
  padding: .7rem 0;
  border-top: 1px solid var(--line);
  font-size: 13.5px;
}

.facts > div:first-child {
  border-top: none;
}

.facts dt {
  color: var(--fg-subtle);
}

.facts dd {
  margin: 0;
  color: var(--fg);
  overflow-wrap: anywhere;
}

@media (max-width: 560px) {
  .facts > div {
    grid-template-columns: 76px minmax(0, 1fr);
  }
}
</style>
