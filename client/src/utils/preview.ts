/*
  图片全屏预览, 替代 ElImageViewer
  用法: Preview(['a.jpg', 'b.jpg'], 1)
  支持 左右切换(按钮/方向键)、Esc 或点击遮罩关闭
  样式见 styles/ui.css 的 .ui-viewer
*/
let viewer: HTMLDivElement | null = null
let onKey: ((e: KeyboardEvent) => void) | null = null

const close = () => {
    if (!viewer) return
    if (onKey) document.removeEventListener('keydown', onKey, true)
    const el = viewer
    viewer = null
    onKey = null
    el.classList.remove('is-in')
    setTimeout(() => el.remove(), 200)
}

const Preview = (urlList: string[], initialIndex = 0) => {
    close()
    const list = urlList.filter(Boolean)
    if (list.length === 0) return
    let index = Math.min(Math.max(initialIndex, 0), list.length - 1)

    const el = document.createElement('div')
    el.className = 'ui-viewer'
    el.innerHTML = `
      <img class="ui-viewer__img" alt="">
      <span class="ui-viewer__count"></span>
      <button type="button" class="ui-viewer__btn ui-viewer__close" data-act="close" aria-label="关闭">✕</button>
      <button type="button" class="ui-viewer__btn ui-viewer__prev" data-act="prev" aria-label="上一张">‹</button>
      <button type="button" class="ui-viewer__btn ui-viewer__next" data-act="next" aria-label="下一张">›</button>`
    const img = el.querySelector('img') as HTMLImageElement
    const count = el.querySelector('.ui-viewer__count') as HTMLElement
    if (list.length < 2) {
        el.querySelector('.ui-viewer__prev')?.remove()
        el.querySelector('.ui-viewer__next')?.remove()
    }

    const show = () => {
        img.src = list[index]
        count.textContent = list.length > 1 ? `${index + 1} / ${list.length}` : ''
    }
    const step = (d: number) => {
        index = (index + d + list.length) % list.length
        show()
    }

    el.addEventListener('click', (e) => {
        const target = e.target as HTMLElement
        const act = target.closest('[data-act]')?.getAttribute('data-act')
        if (act === 'prev') return step(-1)
        if (act === 'next') return step(1)
        if (act === 'close' || target === el) close()
    })
    onKey = (e: KeyboardEvent) => {
        if (e.key === 'Escape') close()
        else if (e.key === 'ArrowLeft') step(-1)
        else if (e.key === 'ArrowRight') step(1)
        else return
        e.stopPropagation()
    }
    document.addEventListener('keydown', onKey, true)

    show()
    document.body.appendChild(el)
    viewer = el
    requestAnimationFrame(() => el.classList.add('is-in'))
}

export { Preview }
