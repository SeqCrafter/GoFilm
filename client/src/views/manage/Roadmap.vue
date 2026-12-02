<template>
  <div class="page">
    <header class="page__head">
      <div>
        <span class="eyebrow">Roadmap</span>
        <h1 class="display-md page__title">开发计划</h1>
        <p class="page__desc">双数据库改造与 tvfans 风格前端重构 · 本地 sqlite / 部署 postgres · 去 Redis</p>
      </div>
      <button class="btn btn-ghost btn-sm" type="button" @click="copyPlan">复制 Markdown</button>
    </header>

    <article class="doc" v-html="html"></article>
  </div>
</template>

<script setup lang="ts">
// 计划文档与项目根目录的 PLAN.md 保持同一份, 构建时以原文注入
import planMd from '../../../../PLAN.md?raw'
import { toast } from '@/utils/toast'

const escapeHtml = (text: string) =>
    text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')

// 行内普通片段: 转义后只处理链接
const linkOf = (text: string) =>
    escapeHtml(text)
        .replace(/\[([^\]]+)\]\(([^)\s]+)\)/g, '<a href="$2" target="_blank" rel="noreferrer">$1</a>')

// 行内代码: 先按反引号切分, 代码外的片段再做链接, 避免代码内的标记被解析
const codeOf = (text: string) =>
    text
        .split('`')
        .map((part, index) => (index % 2 === 1 ? `<code>${escapeHtml(part)}</code>` : linkOf(part)))
        .join('')

// 加粗在最外层切分, 这样 **`xxx` 说明** 这种跨行内代码的加粗也能正确渲染
const inline = (text: string) =>
    text
        .split('**')
        .map((seg, index) => (index % 2 === 1 ? `<strong>${codeOf(seg)}</strong>` : codeOf(seg)))
        .join('')

// 拆分单元格: 去掉首尾竖线, 按竖线切分
const splitRow = (row: string) =>
    row.replace(/^\|/, '').replace(/\|$/, '').split('|').map((cell) => cell.trim())

const renderMarkdown = (md: string) => {
  const lines = md.replace(/\r\n/g, '\n').split('\n')
  const html: string[] = []
  let listType: 'ul' | 'ol' | null = null
  const closeList = () => {
    if (listType) {
      html.push(`</${listType}>`)
      listType = null
    }
  }

  for (let i = 0; i < lines.length; i++) {
    const trimmed = lines[i].trim()

    // 代码块
    if (trimmed.startsWith('```')) {
      closeList()
      const lang = trimmed.slice(3).trim()
      const code: string[] = []
      i++
      while (i < lines.length && !lines[i].trim().startsWith('```')) {
        code.push(lines[i])
        i++
      }
      html.push(`<pre class="code"><code data-lang="${escapeHtml(lang)}">${escapeHtml(code.join('\n'))}</code></pre>`)
      continue
    }

    if (!trimmed) {
      closeList()
      continue
    }

    // 标题
    const heading = /^(#{1,4})\s+(.*)$/.exec(trimmed)
    if (heading) {
      closeList()
      const level = heading[1].length
      html.push(`<h${level}>${inline(heading[2])}</h${level}>`)
      continue
    }

    // 分割线
    if (/^(-{3,}|\*{3,})$/.test(trimmed)) {
      closeList()
      html.push('<hr/>')
      continue
    }

    // 表格
    if (trimmed.startsWith('|')) {
      closeList()
      const rows: string[][] = []
      while (i < lines.length && lines[i].trim().startsWith('|')) {
        const raw = lines[i].trim()
        // 跳过 | --- | --- | 这类分隔行
        if (!/^\|?[\s:|-]+\|?$/.test(raw)) {
          rows.push(splitRow(raw))
        }
        i++
      }
      i--
      if (rows.length > 0) {
        const [head, ...body] = rows
        html.push(
            `<div class="table-wrap"><table><thead><tr>${head.map((c) => `<th>${inline(c)}</th>`).join('')}</tr></thead>`
            + `<tbody>${body.map((r) => `<tr>${r.map((c) => `<td>${inline(c)}</td>`).join('')}</tr>`).join('')}</tbody></table></div>`,
        )
      }
      continue
    }

    // 引用块
    if (trimmed.startsWith('>')) {
      closeList()
      const quote: string[] = []
      while (i < lines.length && lines[i].trim().startsWith('>')) {
        quote.push(lines[i].trim().replace(/^>\s?/, ''))
        i++
      }
      i--
      html.push(`<blockquote>${quote.filter(Boolean).map((q) => `<p>${inline(q)}</p>`).join('')}</blockquote>`)
      continue
    }

    // 无序列表
    const bullet = /^[-*]\s+(.*)$/.exec(trimmed)
    if (bullet) {
      if (listType !== 'ul') {
        closeList()
        html.push('<ul>')
        listType = 'ul'
      }
      html.push(`<li>${inline(bullet[1])}</li>`)
      continue
    }

    // 有序列表
    const ordered = /^\d+\.\s+(.*)$/.exec(trimmed)
    if (ordered) {
      if (listType !== 'ol') {
        closeList()
        html.push('<ol>')
        listType = 'ol'
      }
      html.push(`<li>${inline(ordered[1])}</li>`)
      continue
    }

    // 段落
    closeList()
    html.push(`<p>${inline(trimmed)}</p>`)
  }

  closeList()
  return html.join('\n')
}

const html = renderMarkdown(planMd)

const copyPlan = () => {
  if (!navigator.clipboard) {
    toast.error('当前环境不支持剪贴板, 请直接查看 PLAN.md')
    return
  }
  navigator.clipboard.writeText(planMd)
      .then(() => toast.success('已复制计划全文'))
      .catch(() => toast.error('复制失败, 请直接查看 PLAN.md'))
}
</script>

<style scoped>
.page__head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1.25rem;
  flex-wrap: wrap;
}

.page__title {
  margin-top: .55rem;
}

.page__desc {
  margin-top: .5rem;
  font-size: 13.5px;
  color: var(--fg-faint);
}

.doc {
  padding: clamp(1.25rem, 3vw, 2.25rem);
  background: var(--bg-elevated);
  border: 1px solid var(--line);
  border-radius: var(--r-lg);
  font-size: 14.5px;
  line-height: 1.78;
  color: var(--fg-muted);
}

.doc :deep(h1) {
  font-family: var(--font-display);
  font-size: 1.45rem;
  font-weight: 600;
  line-height: 1.25;
  color: var(--fg);
}

.doc :deep(h2) {
  margin: 2.1rem 0 .8rem;
  padding-top: 1.35rem;
  border-top: 1px solid var(--line);
  font-family: var(--font-display);
  font-size: 1.12rem;
  font-weight: 600;
  color: var(--fg);
}

.doc :deep(h2:first-of-type) {
  margin-top: 1.4rem;
}

.doc :deep(h3) {
  margin: 1.5rem 0 .5rem;
  font-size: 15px;
  font-weight: 600;
  color: var(--fg);
}

.doc :deep(h4) {
  margin: 1.2rem 0 .4rem;
  font-size: 14px;
  font-weight: 600;
  color: var(--fg);
}

.doc :deep(p) {
  margin: .6rem 0;
}

.doc :deep(strong) {
  font-weight: 600;
  color: var(--fg);
}

.doc :deep(ul),
.doc :deep(ol) {
  margin: .65rem 0;
  padding-left: 1.15rem;
  list-style: disc;
}

.doc :deep(ol) {
  list-style: decimal;
}

.doc :deep(li) {
  margin: .32rem 0;
}

.doc :deep(li)::marker {
  color: var(--accent);
}

.doc :deep(code) {
  padding: .12em .38em;
  border-radius: var(--r-xs);
  background: var(--surface-2);
  font-family: ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, monospace;
  font-size: .9em;
  color: var(--fg);
}

.doc :deep(pre.code) {
  overflow-x: auto;
  margin: .9rem 0;
  padding: .9rem 1rem;
  border: 1px solid var(--line);
  border-radius: var(--r-md);
  background: var(--surface);
}

.doc :deep(pre.code code) {
  display: block;
  padding: 0;
  background: none;
  font-size: 12.8px;
  line-height: 1.7;
  white-space: pre;
}

.doc :deep(blockquote) {
  margin: .9rem 0;
  padding: .7rem 1rem;
  border-left: 2px solid var(--accent);
  border-radius: 0 var(--r-sm) var(--r-sm) 0;
  background: var(--surface);
  color: var(--fg-subtle);
}

.doc :deep(blockquote p) {
  margin: .2rem 0;
}

.doc :deep(.table-wrap) {
  margin: .9rem 0 1.2rem;
  overflow-x: auto;
  border: 1px solid var(--line);
  border-radius: var(--r-md);
}

.doc :deep(table) {
  width: 100%;
  border-collapse: collapse;
  font-size: 13.5px;
}

.doc :deep(th),
.doc :deep(td) {
  padding: .55rem .8rem;
  text-align: left;
  vertical-align: top;
  border-bottom: 1px solid var(--line);
}

.doc :deep(th) {
  font-weight: 600;
  color: var(--fg);
  background: var(--surface);
  white-space: nowrap;
}

.doc :deep(tbody tr:last-child td) {
  border-bottom: none;
}

.doc :deep(tbody tr:hover td) {
  background: var(--surface);
}

.doc :deep(hr) {
  height: 1px;
  margin: 1.5rem 0;
  border: none;
  background: var(--line);
}

.doc :deep(a) {
  color: var(--accent);
  text-decoration: underline;
  text-underline-offset: 2px;
  word-break: break-all;
}
</style>
