/*
  Cloudflare Turnstile 人机校验组件
  使用 explicit 模式按需加载官方脚本, 由页面自己决定何时渲染、重置与移除
*/
export const TURNSTILE_SCRIPT = 'https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit'

export interface TurnstileApi {
  render(container: HTMLElement, options: Record<string, unknown>): string
  reset(widgetId: string): void
  remove(widgetId: string): void
}

declare global {
  interface Window {
    turnstile?: TurnstileApi
  }
}

let pending: Promise<TurnstileApi> | null = null

// 脚本只插入一次, 并发调用共用同一个 Promise
export function loadTurnstile(): Promise<TurnstileApi> {
  if (window.turnstile) return Promise.resolve(window.turnstile)
  if (!pending) {
    pending = new Promise<TurnstileApi>((resolve, reject) => {
      const script = document.createElement('script')
      script.src = TURNSTILE_SCRIPT
      script.async = true
      script.onload = () => (window.turnstile ? resolve(window.turnstile) : reject(new Error('Turnstile 未初始化')))
      script.onerror = () => reject(new Error('Turnstile 脚本加载失败'))
      document.head.appendChild(script)
    })
    // 加载失败时清空缓存, 允许下次重新加载
    pending.catch(() => {
      pending = null
    })
  }
  return pending
}
