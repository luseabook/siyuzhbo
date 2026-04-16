import { useUserStore } from '../store/user'

// Declare uni-app global types
declare const uni: any

// 获取 API 基础 URL
function getBaseUrl(): string {
  // #ifdef H5
  return (import.meta as any).env?.VITE_API_BASE_URL || '/api/v1/user'
  // #endif
  // #ifndef H5
  return (import.meta as any).env?.VITE_API_BASE_URL || '/api/v1/user'
  // #endif
}

export interface UploadResponse {
  url: string
  name?: string
  size?: number
  type?: string
}

export interface UploadProgress {
  percent: number
  loaded: number
  total: number
}

export interface UploadOptions {
  filePath: string
  name?: string
  formData?: Record<string, any>
  onProgress?: (progress: UploadProgress) => void
}

/**
 * Upload image file
 */
export function uploadImage(options: UploadOptions): Promise<UploadResponse> {
  return uploadFile({
    ...options,
    url: '/upload/image'
  })
}

/**
 * Upload video file
 */
export function uploadVideo(options: UploadOptions): Promise<UploadResponse> {
  return uploadFile({
    ...options,
    url: '/upload/video'
  })
}

/**
 * Upload any file
 */
export function uploadAnyFile(options: UploadOptions): Promise<UploadResponse> {
  return uploadFile({
    ...options,
    url: '/upload/file'
  })
}

/**
 * Generic upload function using uni.uploadFile
 */
function uploadFile(options: UploadOptions & { url: string }): Promise<UploadResponse> {
  const userStore = useUserStore()
  const baseUrl = getBaseUrl()
  
  return new Promise((resolve, reject) => {
    const uploadTask = uni.uploadFile({
      url: baseUrl + options.url,
      filePath: options.filePath,
      name: options.name || 'file',
      formData: options.formData,
      header: {
        'Authorization': userStore.token ? `Bearer ${userStore.token}` : ''
      },
      success: (res: any) => {
        if (res.statusCode === 200) {
          try {
            const data = JSON.parse(res.data)
            if (data.code === 0) {
              resolve(data.data)
            } else {
              uni.showToast({ title: data.message || '上传失败', icon: 'none' })
              reject(new Error(data.message || 'Upload failed'))
            }
          } catch (e) {
            reject(new Error('Invalid response'))
          }
        } else {
          uni.showToast({ title: '上传失败', icon: 'none' })
          reject(new Error('Upload failed'))
        }
      },
      fail: (err: any) => {
        uni.showToast({ title: '上传失败', icon: 'none' })
        reject(err)
      }
    })
    
    // Progress callback
    if (options.onProgress) {
      uploadTask.onProgressUpdate((res: any) => {
        options.onProgress!({
          percent: res.progress,
          loaded: res.totalBytesSent,
          total: res.totalBytesExpectedToSend
        })
      })
    }
  })
}

/**
 * Choose and upload image
 */
export function chooseAndUploadImage(options?: {
  count?: number
  sizeType?: ('original' | 'compressed')[]
  sourceType?: ('album' | 'camera')[]
  compress?: boolean
  maxSize?: number // in MB
  onProgress?: (progress: UploadProgress) => void
}): Promise<UploadResponse[]> {
  const {
    count = 1,
    sizeType = ['compressed'],
    sourceType = ['album', 'camera'],
    compress = true,
    maxSize = 10,
    onProgress
  } = options || {}
  
  return new Promise((resolve, reject) => {
    uni.chooseImage({
      count,
      sizeType,
      sourceType,
      success: async (res: any) => {
        const results: UploadResponse[] = []
        
        for (const tempFilePath of res.tempFilePaths) {
          try {
            // Check file size
            const fileInfo = await getFileInfo(tempFilePath)
            if (fileInfo.size > maxSize * 1024 * 1024) {
              uni.showToast({ title: `图片大小不能超过${maxSize}MB`, icon: 'none' })
              continue
            }
            
            // Compress if needed
            let filePath = tempFilePath
            if (compress) {
              filePath = await compressImageFile(tempFilePath)
            }
            
            // Upload
            const result = await uploadImage({
              filePath,
              onProgress
            })
            results.push(result)
          } catch (error) {
            console.error('Upload image error:', error)
          }
        }
        
        if (results.length > 0) {
          resolve(results)
        } else {
          reject(new Error('No images uploaded'))
        }
      },
      fail: (err: any) => {
        reject(err)
      }
    })
  })
}

/**
 * Choose and upload video
 */
export function chooseAndUploadVideo(options?: {
  sourceType?: ('album' | 'camera')[]
  maxDuration?: number
  maxSize?: number // in MB
  onProgress?: (progress: UploadProgress) => void
}): Promise<UploadResponse> {
  const {
    sourceType = ['album', 'camera'],
    maxDuration = 60,
    maxSize = 100,
    onProgress
  } = options || {}
  
  return new Promise((resolve, reject) => {
    uni.chooseVideo({
      sourceType,
      maxDuration,
      success: async (res: any) => {
        try {
          // Check file size
          if (res.size > maxSize * 1024 * 1024) {
            uni.showToast({ title: `视频大小不能超过${maxSize}MB`, icon: 'none' })
            reject(new Error('Video too large'))
            return
          }
          
          // Upload
          const result = await uploadVideo({
            filePath: res.tempFilePath,
            onProgress
          })
          resolve(result)
        } catch (error) {
          reject(error)
        }
      },
      fail: (err: any) => {
        reject(err)
      }
    })
  })
}

/**
 * Get file info
 */
function getFileInfo(filePath: string): Promise<{ size: number }> {
  return new Promise((resolve, reject) => {
    uni.getFileInfo({
      filePath,
      success: (res: any) => {
        resolve({ size: res.size })
      },
      fail: (err: any) => {
        reject(err)
      }
    })
  })
}

/**
 * Compress image file
 */
function compressImageFile(filePath: string, quality = 80): Promise<string> {
  return new Promise((resolve) => {
    uni.compressImage({
      src: filePath,
      quality,
      success: (res: any) => {
        resolve(res.tempFilePath)
      },
      fail: () => {
        // If compression fails, return original
        resolve(filePath)
      }
    })
  })
}

/**
 * Format file size for display
 */
export function formatFileSize(bytes: number): string {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}
