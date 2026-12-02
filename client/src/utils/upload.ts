import { ApiPost } from './request'
import { toast } from './toast'

/*
  上传单张图片到 /manage/file/upload, 成功返回图片访问地址, 失败返回 null(已提示错误)
*/
const uploadImage = async (file: File): Promise<string | null> => {
    if (!file.type.startsWith('image/')) {
        toast.error('只能上传图片文件')
        return null
    }
    const formData = new FormData()
    formData.append('file', file)
    try {
        const resp: any = await ApiPost('/manage/file/upload', formData)
        if (resp?.code === 0) {
            toast.success(resp.msg || '上传成功')
            return String(resp.data || '')
        }
        toast.error(resp?.msg || '上传失败')
    } catch {
        // 网络错误已由请求拦截器提示
    }
    return null
}

export { uploadImage }
