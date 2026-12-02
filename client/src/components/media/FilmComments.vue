<template>
  <section class="comments">
    <div class="comments__head"><svg viewBox="0 0 24 24" width="24" height="24" aria-hidden="true"><path d="M20 11.5a8.5 8.5 0 0 1-12 7.8L3 21l1.7-5a8.5 8.5 0 1 1 15.3-4.5Z M8 9h8M8 13h5" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/></svg><h2 class="display-md">评论</h2><span class="comments__count">{{ paging.total }}</span></div>
    <form v-if="loggedIn" class="comments__form" @submit.prevent="publish">
      <textarea v-model.trim="content" maxlength="500" rows="3" placeholder="聊聊这一集…（最多 500 字）"/>
      <div class="comments__form-foot"><span>{{ content.length }}/500</span><button class="btn btn-primary" type="submit" :disabled="posting || !content">{{ posting ? '发布中…' : '发布评论' }}</button></div>
    </form>
    <div v-else class="comments__login">登录后参与讨论 <RouterLink class="btn btn-primary btn-sm" :to="{ path: '/login', query: { redirect: route.fullPath } }">去登录</RouterLink></div>
    <div v-if="loading" class="comments__state">正在加载评论…</div>
    <div v-else-if="failed" class="comments__state">评论加载失败<button class="text-button" type="button" @click="load(1)">重试</button></div>
    <div v-else-if="comments.length" class="comments__list">
      <article v-for="item in comments" :key="item.id" class="comments__item">
        <div class="comments__avatar">{{ (item.nickName || '影').slice(0, 1) }}</div>
        <div class="comments__body"><div class="comments__meta"><b>{{ item.nickName || '用户' }}</b><time>{{ mediaDate(item.createdAt) }}</time><button v-if="String(item.userId) === String(authState.user?.id)" class="text-button comments__delete" type="button" @click="remove(item)">删除</button></div><p>{{ item.content }}</p></div>
      </article>
    </div>
    <div v-else class="comments__state">还没有评论，来发表第一条吧。</div>
    <Pagination v-if="paging.pageCount > 1" :current="paging.current" :page-count="paging.pageCount" @change="load"/>
  </section>
</template>
<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import Pagination from '@/components/common/Pagination.vue'
import { authState, getToken } from '@/utils/token'
import { mediaApi, mediaDate, type CommentEntry, type Paging } from '@/utils/userMedia'
import { confirm } from '@/utils/confirm'
import { toast } from '@/utils/toast'
const props = defineProps<{ mid: string | number; episode: number }>()
const route = useRoute()
const loggedIn = computed(() => Boolean(authState.user && getToken()))
const content = ref('')
const comments = ref<CommentEntry[]>([])
const loading = ref(false); const failed = ref(false); const posting = ref(false)
const paging = ref<Paging>({ current: 1, pageSize: 10, total: 0, pageCount: 1 })
let requestId = 0
const load = async (page = paging.value.current) => {
  const req = ++requestId
  loading.value = true; failed.value = false
  try { const result = await mediaApi.comments(props.mid, props.episode, page); if (req !== requestId) return; comments.value = result.list || []; paging.value = result.paging || paging.value }
  catch { if (req === requestId) failed.value = true }
  finally { if (req === requestId) loading.value = false }
}
const publish = async () => {
  if (!loggedIn.value || posting.value || !content.value.trim()) return
  posting.value = true
  try { await mediaApi.comment(props.mid, props.episode, content.value); content.value = ''; toast.success('评论已发布'); await load(1) }
  catch { /* API layer reports failure */ }
  finally { posting.value = false }
}
const remove = async (item: CommentEntry) => {
  if (!await confirm({ title: '删除评论', message: '确定删除这条评论吗？', danger: true })) return
  try { await mediaApi.deleteComment(item.id); toast.success('评论已删除'); await load(comments.value.length === 1 && paging.value.current > 1 ? paging.value.current - 1 : paging.value.current) }
  catch { /* API layer reports failure */ }
}
watch(() => [props.mid, props.episode], () => { content.value = ''; comments.value = []; paging.value.current = 1; void load(1) })
watch(() => authState.user?.id, () => { content.value = '' })
onMounted(() => load(1))
</script>
<style scoped>
.comments { margin-top: 3rem; }
.comments__head { display:flex; align-items:center; gap:12px; margin-bottom:1.25rem; }
.comments__head > svg { color: var(--accent); }
.comments__head h2 { font-size:clamp(1.5rem, 3vw, 1.9rem); }
.comments__count,.comments__form-foot,.comments__meta { color:var(--fg-subtle); font-size:12px; }
.comments__form { padding:1rem; border:1px solid var(--line); border-radius:var(--r-md); background:var(--surface); }
.comments__form textarea { width:100%; resize:vertical; min-height:82px; padding:.75rem; color:var(--fg); background:transparent; border:0; outline:0; font:inherit; }
.comments__form textarea::placeholder { color:var(--fg-faint); }
.comments__form-foot { display:flex; align-items:center; justify-content:space-between; padding-top:.55rem; border-top:1px solid var(--line); }
.comments__login { display:flex; justify-content:space-between; align-items:center; gap:12px; padding:1rem 1.2rem; color:var(--fg-muted); border:1px solid var(--line); border-radius:20px; background:var(--bg-elevated); font-size:14px; }
.text-button { color:var(--accent); }
.comments__list { margin-top:.4rem; }
.comments__item { display:flex; gap:.8rem; padding:1rem 0; border-bottom:1px solid var(--line); }
.comments__avatar { flex:none; display:grid; place-items:center; width:38px; height:38px; border-radius:50%; color:var(--accent-ink); background:linear-gradient(145deg,var(--glow),var(--accent)); font-weight:600; }
.comments__body { min-width:0; flex:1; }
.comments__meta { display:flex; align-items:center; flex-wrap:wrap; gap:.7rem; }
.comments__meta b { color:var(--fg); font-size:13px; }
.comments__meta time { color:var(--fg-faint); }
.comments__body p { margin:.45rem 0 0; line-height:1.65; white-space:pre-wrap; overflow-wrap:anywhere; color:var(--fg-muted); font-size:14px; }
.comments__delete { margin-left:auto; }
.comments__state { padding:2rem 0; text-align:center; color:var(--fg-subtle); font-size:14px; }
.comments__state button { margin-left:.7rem; }
.text-button { font-size:12px; }
</style>
