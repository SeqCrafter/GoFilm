/*
  轻量消息提示, 替代 ElMessage
  用法: toast.success('保存成功') / toast.error(resp.msg)
  样式见 styles/ui.css 的 .ui-toast
*/
type ToastType = 'success' | 'error' | 'warning' | 'info'

let host: HTMLDivElement | null = null

const ensureHost = () => {
    if (host && document.body.contains(host)) return host
    host = document.createElement('div')
    host.className = 'ui-toast-host'
    host.setAttribute('role', 'status')
    host.setAttribute('aria-live', 'polite')
    document.body.appendChild(host)
    return host
}

const icons: Record<ToastType, string> = {
    success: 'M5 12.5l4.2 4.2L19 7',
    error: 'M7 7l10 10M17 7L7 17',
    warning: 'M12 7v6m0 3.5v.5',
    info: 'M12 11v6m0-9.5v.5',
}

const show = (message: string, type: ToastType = 'info', duration = 2600) => {
    if (!message) return
    const el = document.createElement('div')
    el.className = `ui-toast ui-toast--${type}`
    el.innerHTML = `<span class="ui-toast__icon"><svg viewBox="0 0 24 24" width="14" height="14" aria-hidden="true">` +
        `<path d="${icons[type]}" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"/></svg></span>`
    const text = document.createElement('span')
    text.className = 'ui-toast__text'
    text.textContent = message
    el.appendChild(text)
    ensureHost().appendChild(el)
    requestAnimationFrame(() => el.classList.add('is-in'))
    const remove = () => {
        el.classList.remove('is-in')
        setTimeout(() => el.remove(), 260)
    }
    const timer = setTimeout(remove, duration)
    el.addEventListener('click', () => {
        clearTimeout(timer)
        remove()
    })
}

const toast = {
    success: (msg: string, duration?: number) => show(msg, 'success', duration),
    error: (msg: string, duration?: number) => show(msg, 'error', duration),
    warning: (msg: string, duration?: number) => show(msg, 'warning', duration),
    info: (msg: string, duration?: number) => show(msg, 'info', duration),
    // 统一处理后端 {code, msg} 响应: code=0 提示成功, 否则提示失败; 返回是否成功
    result: (resp: any, okMsg?: string) => {
        const ok = resp?.code === 0
        if (ok) show(okMsg || resp?.msg || '操作成功', 'success')
        else show(resp?.msg || '操作失败', 'error')
        return ok
    },
}

export { toast }
