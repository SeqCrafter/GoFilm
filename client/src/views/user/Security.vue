<template>
  <div class="pane">
    <section class="card">
      <header class="card__head">
        <h2 class="card__title">修改密码</h2>
        <p class="card__desc">修改后其它设备上的登录状态仍然有效，下次登录请使用新密码。</p>
      </header>

      <form class="form" @submit.prevent="submit">
        <label class="field">
          <span class="field__label">当前密码</span>
          <input v-model="form.password" class="field__input" type="password" autocomplete="current-password"
                 placeholder="输入当前密码"/>
        </label>
        <label class="field">
          <span class="field__label">新密码</span>
          <input v-model="form.newPassword" class="field__input" type="password" autocomplete="new-password"
                 placeholder="输入新密码"/>
          <span class="field__hint">8-12 位，需同时包含大写字母、小写字母、数字与特殊字符</span>
        </label>
        <label class="field">
          <span class="field__label">确认新密码</span>
          <input v-model="form.confirm" class="field__input" type="password" autocomplete="new-password"
                 placeholder="再次输入新密码"/>
        </label>
        <button class="btn btn-primary btn-sm field__submit" type="submit" :disabled="saving">
          {{ saving ? '提交中…' : '修改密码' }}
        </button>
      </form>
    </section>

    <section class="card">
      <header class="card__head">
        <h2 class="card__title">登录账号</h2>
      </header>
      <div class="login-account">
        <div>
          <b>{{ account.userName || '—' }}</b>
          <p>{{ account.email || '未绑定邮箱' }}</p>
        </div>
        <RouterLink class="btn btn-ghost btn-sm" to="/me">修改资料</RouterLink>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ApiGet, ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { authState, setUser } from '@/utils/token'

const form = reactive({ password: '', newPassword: '', confirm: '' })
const account = reactive<Record<string, any>>({})
const saving = ref(false)

const submit = () => {
  if (saving.value) return
  if (!form.password || !form.newPassword) {
    toast.error('请填写当前密码与新密码')
    return
  }
  if (form.newPassword !== form.confirm) {
    toast.error('两次输入的新密码不一致')
    return
  }
  saving.value = true
  ApiPost('/changePassword', { password: form.password, newPassword: form.newPassword }).then((resp: any) => {
    if (resp?.code !== 0) {
      toast.error(resp?.msg || '密码修改失败，请重试')
      return
    }
    toast.success('密码已修改')
    form.password = ''
    form.newPassword = ''
    form.confirm = ''
  }).catch(() => undefined).finally(() => (saving.value = false))
}

onMounted(() => {
  Object.assign(account, authState.user || {})
  ApiGet('/user/info').then((resp: any) => {
    if (resp?.code !== 0) return
    Object.assign(account, resp.data)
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

.form {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  max-width: 460px;
  padding-top: 1.15rem;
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

.login-account {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding-top: 1.15rem;
}

.login-account b {
  font-size: 14px;
  font-weight: 600;
}

.login-account p {
  margin-top: .15rem;
  font-size: 12.5px;
  color: var(--fg-subtle);
}
</style>
