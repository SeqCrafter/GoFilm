<template>
  <div class="page">
    <UiPageHead eyebrow="Gallery" title="文件管理" :desc="`已上传图片 ${page.total} 张, 支持拖拽或批量上传`"/>

    <div class="wall">
      <UiUpload class="wall__add" drop multiple @file="onFile">
        <div class="drop-zone">
          <span v-if="pendingCount" class="ui-btn__spin"/>
          <UiIcon v-else name="plus" :size="26"/>
          <span>{{ pendingCount ? `上传中 ${pendingCount}` : '上传图片' }}</span>
        </div>
      </UiUpload>

      <figure v-for="(file, i) in photoWall" :key="file.ID" class="wall__item">
        <img :src="file.link" alt="" loading="lazy"/>
        <figcaption class="wall__actions">
          <button type="button" class="wall__btn" title="预览" aria-label="预览" @click="preview(i)">
            <UiIcon name="zoom" :size="18"/>
          </button>
          <button type="button" class="wall__btn" title="复制链接" aria-label="复制链接" @click="copyLink(file.link)">
            <UiIcon name="link" :size="18"/>
          </button>
          <button type="button" class="wall__btn wall__btn--danger" title="删除" aria-label="删除" @click="delImage(file)">
            <UiIcon name="delete" :size="18"/>
          </button>
        </figcaption>
      </figure>
    </div>

    <div class="admin-toolbar wall__pager">
      <UiPagination v-model:current="page.current" :page-size="page.pageSize" :total="page.total" hide-on-single-page
                    @change="getPhotoPage"/>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ApiGet } from '@/utils/request'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { uploadImage } from '@/utils/upload'
import { Preview } from '@/utils/preview'
import { UiIcon, UiPageHead, UiPagination, UiUpload } from '@/components/ui'

const photoWall = ref<any[]>([])
// 每页数量由后端固定为 39
const page = reactive({ current: 1, pageSize: 39, pageCount: 0, total: 0 })
const pendingCount = ref(0)

const getPhotoPage = () => {
  ApiGet('/manage/file/list', { current: page.current }).then((resp: any) => {
    if (resp.code === 0) {
      photoWall.value = resp.data.list || []
      Object.assign(page, resp.data.page)
    } else {
      toast.error(resp.msg)
    }
  })
}

// 多个文件逐个上传, 全部完成后刷新一次
const onFile = async (file: File) => {
  pendingCount.value++
  await uploadImage(file)
  pendingCount.value--
  if (pendingCount.value === 0) getPhotoPage()
}

const delImage = async (file: any) => {
  if (!(await confirm({ title: '删除图片', message: '删除后引用该图片的位置将无法显示, 是否继续?', danger: true, confirmText: '删除' }))) return
  ApiGet('/manage/file/del', { id: file.ID }).then((resp: any) => {
    if (toast.result(resp)) getPhotoPage()
  })
}

const preview = (index: number) => Preview(photoWall.value.map((item) => item.link), index)

const copyLink = (link: string) => {
  const url = new URL(link, window.location.origin).href
  if (!navigator.clipboard) return toast.info(url, 5000)
  navigator.clipboard.writeText(url).then(() => toast.success('图片链接已复制')).catch(() => toast.info(url, 5000))
}

onMounted(getPhotoPage)
</script>

<style scoped>
.wall {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: .85rem;
}

.wall__add,
.wall__item {
  aspect-ratio: 1;
}

.drop-zone {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: .45rem;
  width: 100%;
  height: 100%;
  font-size: 13px;
  color: var(--fg-subtle);
  border-radius: var(--r-md);
  border: 1.5px dashed var(--line-strong);
  background: var(--bg-elevated);
  transition: all .18s var(--ease);
}

.wall__add:hover .drop-zone {
  border-color: var(--accent);
  color: var(--accent);
}

.wall__item {
  position: relative;
  margin: 0;
  overflow: hidden;
  border-radius: var(--r-md);
  background: var(--surface-2);
  border: 1px solid var(--line);
}

.wall__item img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.wall__actions {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: .4rem;
  background: rgb(28 24 20 / .5);
  opacity: 0;
  transition: opacity .18s var(--ease);
}

.wall__item:hover .wall__actions,
.wall__item:focus-within .wall__actions {
  opacity: 1;
}

.wall__btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  color: #fff;
  border-radius: 50%;
  background: rgb(255 255 255 / .16);
}

.wall__btn:hover {
  background: rgb(255 255 255 / .3);
}

.wall__btn--danger:hover {
  background: var(--danger);
}

.wall__pager {
  justify-content: center;
}

@media (hover: none) {
  .wall__actions {
    top: auto;
    height: 46px;
    opacity: 1;
  }
}
</style>
