<template>
  <footer class="footer">
    <div class="shell">
      <div class="footer__top">
        <div class="footer__brand">
          <div class="footer__logo">
            <span class="brand__tile">
              <svg viewBox="0 0 24 24" width="17" height="17" aria-hidden="true">
                <path fill="currentColor"
                      d="M4 5.5A1.5 1.5 0 015.5 4h9A1.5 1.5 0 0116 5.5v13a1.5 1.5 0 01-1.5 1.5h-9A1.5 1.5 0 014 18.5zm13 3.2 3.3 2.3a.8.8 0 001.2-.7V6.7a.8.8 0 00-1.2-.7L17 8.3z"/>
              </svg>
            </span>
            <span class="footer__name">{{ site.siteName || 'GoFilm' }}</span>
          </div>
          <p class="footer__tagline">{{ site.describe || '影片、剧集、综艺、动漫与短剧在线观看' }}</p>
        </div>

        <div class="footer__cols">
          <div v-if="navs.length" class="footer__col">
            <h4 class="footer__h">片库</h4>
            <div class="footer__links">
              <RouterLink v-for="n in navs" :key="n.id" class="footer__link"
                          :to="`/vod/type/${n.id}`">{{ n.name }}
              </RouterLink>
            </div>
          </div>
          <div class="footer__col">
            <h4 class="footer__h">发现</h4>
            <div class="footer__links footer__links--single">
              <RouterLink class="footer__link" to="/rank">排行榜</RouterLink>
              <RouterLink class="footer__link" to="/topic">专题合集</RouterLink>
              <RouterLink class="footer__link" to="/search">搜索影片</RouterLink>
            </div>
          </div>
        </div>
      </div>

      <div class="footer__bottom">
        <span>© {{ year }} {{ site.siteName || 'GoFilm' }}. All rights reserved.</span>
        <span class="footer__legal">本站所有内容均来自互联网公开引用资源，仅供学习交流</span>
      </div>
    </div>
  </footer>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ApiGet } from '@/utils/request'

const site = ref<Record<string, any>>({})
const navs = ref<any[]>([])
const year = new Date().getFullYear()

onMounted(() => {
  ApiGet('/config/basic').then((resp: any) => {
    if (resp?.code === 0) site.value = resp.data
  })
  ApiGet('/navCategory').then((resp: any) => {
    if (resp?.code === 0 && Array.isArray(resp.data)) navs.value = resp.data
  })
})
</script>

<style scoped>
.footer {
  margin-top: var(--space-section);
  padding-top: 2.5rem;
  border-top: 1px solid var(--line);
}

.footer__top {
  display: flex;
  justify-content: space-between;
  gap: 3rem;
  padding-bottom: 2.5rem;
  flex-wrap: wrap;
}

.footer__brand {
  max-width: 22rem;
}

.footer__logo {
  display: flex;
  align-items: center;
  gap: .65rem;
}

.brand__tile {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: var(--r-full);
  color: var(--accent-ink);
  background: linear-gradient(145deg, var(--glow), var(--accent));
}

.footer__name {
  font-family: var(--font-display);
  font-size: 22px;
  font-weight: 600;
  color: var(--fg);
}

.footer__tagline {
  margin-top: .75rem;
  font-size: 14px;
  color: var(--fg-muted);
}

.footer__cols {
  display: flex;
  gap: clamp(2rem, 6vw, 5rem);
  flex-wrap: wrap;
}

.footer__col {
  display: flex;
  flex-direction: column;
  gap: .6rem;
  min-width: 6rem;
}

/* 分类多时按两列排, 不再用空标题凑第二栏 */
.footer__links {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: .45rem 1.75rem;
}

.footer__links--single {
  grid-template-columns: minmax(0, 1fr);
}

@media (max-width: 640px) {
  .footer__links {
    gap: .45rem 1.25rem;
  }
}

.footer__h {
  margin-bottom: .1rem;
  font-size: 12px;
  font-weight: 600;
  letter-spacing: .06em;
  color: var(--fg);
}

.footer__link {
  font-size: 14px;
  color: var(--fg-muted);
  transition: color .2s var(--ease);
}

.footer__link:hover {
  color: var(--accent);
}

.footer__bottom {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 1.1rem 0 2.5rem;
  border-top: 1px solid var(--line);
  font-size: 12px;
  color: var(--fg-subtle);
  flex-wrap: wrap;
}

.footer__legal {
  text-align: end;
}
@media (max-width: 640px) {
  .footer__top { gap: 1.75rem; }
  .footer__bottom { gap: .4rem; }
  .footer__legal { text-align: start; }
}
</style>
