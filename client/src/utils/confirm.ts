/*
  确认弹窗, 替代 ElMessageBox.confirm
  用法: if (await confirm({ title: '删除', message: '确认删除?' , danger: true })) { ... }
  点击确认 resolve(true), 取消/遮罩/Esc resolve(false), 不会 reject
  样式见 styles/ui.css 的 .ui-confirm
*/
interface ConfirmOptions {
    title?: string
    message: string
    confirmText?: string
    cancelText?: string
    danger?: boolean
}

const confirm = (opts: ConfirmOptions | string): Promise<boolean> => {
    const o: ConfirmOptions = typeof opts === 'string' ? { message: opts } : opts
    return new Promise((resolve) => {
        const prevFocus = document.activeElement as HTMLElement | null
        const mask = document.createElement('div')
        mask.className = 'ui-confirm'
        mask.innerHTML = `
          <div class="ui-confirm__box" role="alertdialog" aria-modal="true">
            <h3 class="ui-confirm__title"></h3>
            <p class="ui-confirm__msg"></p>
            <div class="ui-confirm__foot">
              <button type="button" class="ui-btn ui-btn--default" data-act="cancel"></button>
              <button type="button" class="ui-btn ${o.danger ? 'ui-btn--danger' : 'ui-btn--primary'}" data-act="ok"></button>
            </div>
          </div>`
        mask.querySelector('.ui-confirm__title')!.textContent = o.title || '操作确认'
        mask.querySelector('.ui-confirm__msg')!.textContent = o.message
        mask.querySelector('[data-act="cancel"]')!.textContent = o.cancelText || '取消'
        const okBtn = mask.querySelector('[data-act="ok"]') as HTMLButtonElement
        okBtn.textContent = o.confirmText || '确认'

        const done = (val: boolean) => {
            document.removeEventListener('keydown', onKey, true)
            mask.classList.remove('is-in')
            setTimeout(() => mask.remove(), 200)
            prevFocus?.focus?.()
            resolve(val)
        }
        const onKey = (e: KeyboardEvent) => {
            if (e.key === 'Escape') {
                e.stopPropagation()
                done(false)
            }
        }
        mask.addEventListener('click', (e) => {
            const target = e.target as HTMLElement
            if (target === mask) return done(false)
            const act = target.closest('[data-act]')?.getAttribute('data-act')
            if (act) done(act === 'ok')
        })
        document.addEventListener('keydown', onKey, true)
        document.body.appendChild(mask)
        requestAnimationFrame(() => {
            mask.classList.add('is-in')
            okBtn.focus()
        })
    })
}

export { confirm }
export type { ConfirmOptions }
