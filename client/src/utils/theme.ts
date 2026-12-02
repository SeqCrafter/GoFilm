// 全局主题标记, 供请求层等非组件代码使用
let globalTheme = 'light'

export const setGlobalTheme = (dark: boolean) => {
  globalTheme = dark ? 'dark' : 'light'
}

export const getGlobalTheme = () => globalTheme
