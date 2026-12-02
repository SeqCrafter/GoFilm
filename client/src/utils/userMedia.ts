import { ApiGet, ApiPost } from './request'
import { toast } from './toast'

export interface Paging { current: number; pageSize: number; total: number; pageCount: number }
export interface MovieBasicInfo { id: string | number; name: string; picture?: string; remarks?: string }
export interface HistoryEntry {
  mid: string | number; movie?: MovieBasicInfo; sourceId: string; episodeIndex: number
  episode: string; progress: number; duration: number; updatedAt?: string
}
export interface FavoriteEntry { mid: string | number; movie?: MovieBasicInfo; createdAt?: string }
export interface CommentEntry { id: string | number; userId: string | number; nickName: string; content: string; createdAt: string }
export interface Page<T> { list: T[]; paging: Paging }

// Transport failures are toasted by request.ts; application failures are handled here.
async function data<T>(request: Promise<unknown>): Promise<T> {
  const response = await request as { code: number; data: T; msg?: string }
  if (response?.code !== 0) {
    const message = response?.msg || '操作失败，请重试'
    toast.error(message)
    throw new Error(message)
  }
  return response.data
}
export const mediaApi = {
  comments: (mid: string | number, episode: number, current = 1) => data<Page<CommentEntry>>(ApiGet('/comments', { mid, episode, current, pageSize: 10 })),
  comment: (mid: string | number, episode: number, content: string) => data(ApiPost('/user/comments', { mid, episode, content })),
  deleteComment: (id: string | number) => data(ApiPost('/user/comments/delete', { id })),
  checkFavorite: (mid: string | number) => data<{ favorite: boolean }>(ApiGet('/user/favorites/check', { mid })),
  favorite: (mid: string | number, favorite: boolean) => data<{ favorite: boolean }>(ApiPost('/user/favorites', { mid, favorite })),
  favorites: (current = 1) => data<Page<FavoriteEntry>>(ApiGet('/user/favorites', { current, pageSize: 12 })),
  history: (current = 1) => data<Page<HistoryEntry>>(ApiGet('/user/history', { current, pageSize: 12 })),
  findHistory: (mid: string | number) => data<HistoryEntry | null>(ApiGet('/user/history/find', { mid })),
  saveHistory: (entry: HistoryEntry) => data(ApiPost('/user/history', entry)),
  deleteHistory: (mid: string | number) => data(ApiPost('/user/history/delete', { mid })),
  clearHistory: () => data(ApiPost('/user/history/clear', {})),
}
export const playLocation = (mid: string | number, sid: string | number, ep: number) => ({
  path: '/vod/play', query: { id: String(mid), sid: String(sid), ep: String(Math.max(0, ep)) },
})
export const playUrl = (mid: string | number, sid: string | number, ep: number) => {
  const url = new URL('/vod/play', window.location.origin)
  url.search = new URLSearchParams(playLocation(mid, sid, ep).query).toString()
  return url.href
}
export const mediaTime = (seconds: number) => {
  const value = Math.max(0, Math.floor(Number(seconds) || 0))
  return `${Math.floor(value / 60)}:${String(value % 60).padStart(2, '0')}`
}
export const mediaDate = (value?: string) => {
  if (!value) return ''
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString('zh-CN')
}
