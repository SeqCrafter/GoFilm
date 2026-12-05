import { ApiGet, ApiPost } from '@/utils/request'

export interface ManagedUser {
  id: number
  userName: string
  nickName: string
  email: string
  role: string
  status: number
  createdAt: string
}

export interface ManagedComment {
  id: number
  userId: number
  userName: string
  nickName: string
  mid: string | number
  movieName: string
  episode: number
  content: string
  createdAt: string
}

export interface ManagePaging {
  current: number
  pageSize: number
  total: number
  pageCount: number
}

interface ListResponse<T> {
  code: number
  msg: string
  data: { list: T[]; paging: ManagePaging }
}

export const listManagedUsers = (params: {
  current: number; pageSize: number; keyword?: string; role?: string; status?: number
}) => ApiGet('/manage/user/list', params) as Promise<ListResponse<ManagedUser>>

export const changeManagedUserStatus = (id: number, status: number) => ApiPost('/manage/user/status', { id, status })

export const deleteManagedUser = (id: number) => ApiPost('/manage/user/delete', { id })

export const updateManagedUser = (payload: { id: number; nickName: string; email: string; role: string }) =>
  ApiPost('/manage/user/update', payload)

export const listManagedComments = (params: {
  current: number; pageSize: number; keyword?: string; userId?: number; mid?: string | number; episode?: number
}) => ApiGet('/manage/comments/list', params) as Promise<ListResponse<ManagedComment>>

export const deleteManagedComment = (id: number) => ApiPost('/manage/comments/delete', { id })
