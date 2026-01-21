import request from './request'

// Upload API types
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

/**
 * Upload image file
 * POST /api/v1/operator/upload/image
 */
export function uploadImage(
  file: File,
  onProgress?: (progress: UploadProgress) => void
): Promise<UploadResponse> {
  const formData = new FormData()
  formData.append('file', file)
  
  return request.post<{ code: number; data: UploadResponse }>('/operator/upload/image', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
    onUploadProgress: (progressEvent) => {
      if (onProgress && progressEvent.total) {
        onProgress({
          percent: Math.round((progressEvent.loaded * 100) / progressEvent.total),
          loaded: progressEvent.loaded,
          total: progressEvent.total
        })
      }
    }
  }).then(res => res.data)
}

/**
 * Upload video file
 * POST /api/v1/operator/upload/video
 */
export function uploadVideo(
  file: File,
  onProgress?: (progress: UploadProgress) => void
): Promise<UploadResponse> {
  const formData = new FormData()
  formData.append('file', file)
  
  return request.post<{ code: number; data: UploadResponse }>('/operator/upload/video', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
    onUploadProgress: (progressEvent) => {
      if (onProgress && progressEvent.total) {
        onProgress({
          percent: Math.round((progressEvent.loaded * 100) / progressEvent.total),
          loaded: progressEvent.loaded,
          total: progressEvent.total
        })
      }
    }
  }).then(res => res.data)
}

/**
 * Upload any file
 * POST /api/v1/operator/upload/file
 */
export function uploadFile(
  file: File,
  onProgress?: (progress: UploadProgress) => void
): Promise<UploadResponse> {
  const formData = new FormData()
  formData.append('file', file)
  
  return request.post<{ code: number; data: UploadResponse }>('/operator/upload/file', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
    onUploadProgress: (progressEvent) => {
      if (onProgress && progressEvent.total) {
        onProgress({
          percent: Math.round((progressEvent.loaded * 100) / progressEvent.total),
          loaded: progressEvent.loaded,
          total: progressEvent.total
        })
      }
    }
  }).then(res => res.data)
}

/**
 * Compress image before upload (client-side)
 */
export function compressImage(
  file: File,
  options: {
    maxWidth?: number
    maxHeight?: number
    quality?: number
  } = {}
): Promise<File> {
  const { maxWidth = 1920, maxHeight = 1920, quality = 0.8 } = options
  
  return new Promise((resolve, reject) => {
    // If not an image, return original file
    if (!file.type.startsWith('image/')) {
      resolve(file)
      return
    }
    
    const reader = new FileReader()
    reader.onload = (e) => {
      const img = new Image()
      img.onload = () => {
        let { width, height } = img
        
        // Calculate new dimensions
        if (width > maxWidth || height > maxHeight) {
          const ratio = Math.min(maxWidth / width, maxHeight / height)
          width = Math.round(width * ratio)
          height = Math.round(height * ratio)
        }
        
        // Create canvas and draw image
        const canvas = document.createElement('canvas')
        canvas.width = width
        canvas.height = height
        const ctx = canvas.getContext('2d')
        if (!ctx) {
          resolve(file)
          return
        }
        ctx.drawImage(img, 0, 0, width, height)
        
        // Convert to blob
        canvas.toBlob(
          (blob) => {
            if (blob) {
              const compressedFile = new File([blob], file.name, {
                type: file.type,
                lastModified: Date.now()
              })
              resolve(compressedFile)
            } else {
              resolve(file)
            }
          },
          file.type,
          quality
        )
      }
      img.onerror = () => resolve(file)
      img.src = e.target?.result as string
    }
    reader.onerror = () => reject(reader.error)
    reader.readAsDataURL(file)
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

/**
 * Check if file type is allowed
 */
export function isAllowedFileType(file: File, accept: string): boolean {
  if (!accept) return true
  
  const acceptTypes = accept.split(',').map(t => t.trim().toLowerCase())
  const fileType = file.type.toLowerCase()
  const fileExt = '.' + file.name.split('.').pop()?.toLowerCase()
  
  return acceptTypes.some(type => {
    if (type.startsWith('.')) {
      return fileExt === type
    }
    if (type.endsWith('/*')) {
      return fileType.startsWith(type.replace('/*', '/'))
    }
    return fileType === type
  })
}
